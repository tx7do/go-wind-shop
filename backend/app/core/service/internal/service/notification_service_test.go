package service

import (
	"context"
	"errors"
	"testing"

	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	notifyV1 "go-wind-shop/api/gen/go/notification/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/channel"
	"go-wind-shop/app/core/service/internal/data/ent/notificationrule"
	"go-wind-shop/pkg/task"
)

type fakeSender struct {
	ch  notifyV1.Channel
	err error
}

func (f *fakeSender) Channel() notifyV1.Channel { return f.ch }
func (f *fakeSender) Send(_ context.Context, _ *channel.SendRequest) (*channel.SendReceipt, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &channel.SendReceipt{ChannelID: 1, ProviderID: "prov-123"}, nil
}

type fakeEnqueuer struct {
	called int
	err    error
}

func (f *fakeEnqueuer) NewTask(_ string, _ any, _ ...asynq.Option) error {
	f.called++
	return f.err
}

func TestNotificationService_SendDispatchAndSweep(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	deliveryRepo := data.NewNotificationDeliveryRepo(bCtx, env.entClient)
	ruleRepo := data.NewNotificationRuleRepo(bCtx, env.entClient)
	tplRepo := data.NewNotificationTemplateRepo(bCtx, env.entClient)

	reg := channel.NewRegistry()
	reg.Register(&fakeSender{ch: notifyV1.Channel_EMAIL})
	svc := NewNotificationService(bCtx, deliveryRepo, ruleRepo, tplRepo, reg)

	// Validation guards
	_, err := svc.SendDirect(env.ctx, nil)
	assert.Error(t, err)
	_, err = svc.SendDirect(env.ctx, &notifyV1.SendDirectNotificationRequest{Target: "a@b.com"})
	assert.Error(t, err)

	// No enabled rule and no explicit channel -> error
	_, err = svc.SendDirect(env.ctx, &notifyV1.SendDirectNotificationRequest{
		EventType: notifyV1.EventType_MONITOR_ALERT,
		Target:    "alice@example.com",
		Title:     "Hello",
		Content:   "World",
	})
	assert.Error(t, err)

	// Explicit channel sync send succeeds
	resp, err := svc.SendDirect(env.ctx, &notifyV1.SendDirectNotificationRequest{
		EventType: notifyV1.EventType_MONITOR_ALERT,
		Channel:   notifyV1.Channel_EMAIL.Enum(),
		Target:    "alice@example.com",
		Title:     "Hello",
		Content:   "World",
	})
	require.NoError(t, err)
	assert.Equal(t, notifyV1.DeliveryStatus_SENT, resp.GetStatus())

	// Unregistered channel -> FAILED
	_, err = svc.SendDirect(env.ctx, &notifyV1.SendDirectNotificationRequest{
		EventType: notifyV1.EventType_MONITOR_ALERT,
		Channel:   notifyV1.Channel_WEBHOOK.Enum(),
		Target:    "https://example.com",
		Title:     "Hi",
		Content:   "Body",
	})
	assert.Error(t, err)

	// Seed async rule -> enqueued SENDING
	env.client.NotificationRule.Create().
		SetEventType(notificationrule.EventTypeChannelTestEmail).
		SetChannel(notificationrule.ChannelEmail).
		SetIsEnabled(true).
		SetIsAsync(true).
		SaveX(env.ctx)
	enq := &fakeEnqueuer{}
	svc.RegisterTaskEnqueuer(enq)

	asyncResp, err := svc.SendDirect(env.ctx, &notifyV1.SendDirectNotificationRequest{
		EventType: notifyV1.EventType_CHANNEL_TEST_EMAIL,
		Target:    "bob@example.com",
		Title:     "Async",
		Content:   "Body",
	})
	require.NoError(t, err)
	assert.Equal(t, notifyV1.DeliveryStatus_SENDING, asyncResp.GetStatus())
	assert.Equal(t, 1, enq.called)

	// AsyncNotificationDispatch settles delivery as SENT
	require.NoError(t, svc.AsyncNotificationDispatch(env.ctx, task.NotificationDispatchTaskType, &task.NotificationDispatchTaskData{
		DeliveryId: asyncResp.GetDeliveryId(),
		Target:     "bob@example.com",
		Title:      "Async",
		Content:    "Body",
	}))
	got, err := svc.GetDelivery(env.ctx, &notifyV1.GetNotificationDeliveryRequest{Id: asyncResp.GetDeliveryId()})
	require.NoError(t, err)
	assert.Equal(t, notifyV1.DeliveryStatus_SENT, got.GetStatus())

	// Second dispatch is idempotent no-op
	require.NoError(t, svc.AsyncNotificationDispatch(env.ctx, task.NotificationDispatchTaskType, &task.NotificationDispatchTaskData{
		DeliveryId: asyncResp.GetDeliveryId(),
	}))

	// ListDelivery
	listResp, err := svc.ListDelivery(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(listResp.GetItems()), 2)

	// Sweep & env parsing
	t.Setenv("NOTIFICATION_DELIVERY_STALE_MINUTES", "20")
	assert.Equal(t, deliverySweepMinStaleAfter*2, svc.deliveryStaleAfter(env.ctx))
	t.Setenv("NOTIFICATION_DELIVERY_STALE_MINUTES", "3")
	assert.Equal(t, deliverySweepMinStaleAfter, svc.deliveryStaleAfter(env.ctx))
	t.Setenv("NOTIFICATION_DELIVERY_STALE_MINUTES", "bad")
	assert.Equal(t, deliverySweepDefaultStaleAfter, svc.deliveryStaleAfter(env.ctx))
	require.NoError(t, svc.AsyncDeliverySweep(task.NotificationDeliverySweepTaskType, nil))

	// maskTarget helper
	assert.Equal(t, "1024", maskTarget(notifyV1.Channel_INTERNAL, "1024"))
	assert.Equal(t, "a***@example.com", maskTarget(notifyV1.Channel_EMAIL, "alice@example.com"))
	assert.Equal(t, "****5678", maskTarget(notifyV1.Channel_SMS, "12345678"))
	assert.Equal(t, "****", maskTarget(notifyV1.Channel_SMS, "12"))

	// Template error path
	assert.Error(t, svc.applyTemplate(env.ctx, &notifyV1.SendDirectNotificationRequest{TemplateCode: trans.Ptr("missing")}))

	// Error dispatch retry path
	regErr := channel.NewRegistry()
	regErr.Register(&fakeSender{ch: notifyV1.Channel_EMAIL, err: errors.New("smtp down")})
	svcErr := NewNotificationService(bCtx, deliveryRepo, ruleRepo, tplRepo, regErr)
	_, err = svcErr.SendDirect(env.ctx, &notifyV1.SendDirectNotificationRequest{
		EventType: notifyV1.EventType_MONITOR_ALERT,
		Channel:   notifyV1.Channel_EMAIL.Enum(),
		Target:    "fail@example.com",
		Title:     "Fail",
		Content:   "Body",
	})
	assert.Error(t, err)
}
