package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"

	notifyV1 "go-wind-shop/api/gen/go/notification/service/v1"
	"go-wind-shop/app/core/service/internal/data"
)

func TestNotificationChannelTemplateRuleServices_CRUD(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	uCtx := newUserCtx(1, 0)
	fn := &fakeNotifier{}

	// --- NotificationChannelService ---
	chRepo := data.NewNotificationChannelRepo(bCtx, env.entClient)
	chSvc := NewNotificationChannelService(bCtx, chRepo, fn)

	_, err := chSvc.Get(uCtx, nil)
	assert.Error(t, err)
	_, err = chSvc.Create(uCtx, nil)
	assert.Error(t, err)
	_, err = chSvc.Update(uCtx, nil)
	assert.Error(t, err)
	_, err = chSvc.SendTestEmail(uCtx, nil)
	assert.Error(t, err)

	ch, err := chSvc.Create(uCtx, &notifyV1.CreateNotificationChannelRequest{
		Data: &notifyV1.NotificationChannel{
			Name: trans.Ptr("Main SMTP"),
			Type: notifyV1.NotificationChannel_EMAIL.Enum(),
		},
	})
	require.NoError(t, err)
	require.NotZero(t, ch.GetId())

	chList, err := chSvc.List(uCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Len(t, chList.GetItems(), 1)

	gotCh, err := chSvc.Get(uCtx, &notifyV1.GetNotificationChannelRequest{Id: ch.GetId()})
	require.NoError(t, err)
	assert.Equal(t, "Main SMTP", gotCh.GetName())

	_, err = chSvc.Update(uCtx, &notifyV1.UpdateNotificationChannelRequest{
		Id:   ch.GetId(),
		Data: &notifyV1.NotificationChannel{Name: trans.Ptr("Main SMTP v2"), Type: notifyV1.NotificationChannel_EMAIL.Enum()},
	})
	require.NoError(t, err)

	_, err = chSvc.SendTestEmail(uCtx, &notifyV1.SendTestEmailRequest{Id: ch.GetId(), Recipient: "ops@example.com"})
	require.NoError(t, err)
	_, err = chSvc.SendTest(uCtx, &notifyV1.SendTestRequest{Id: ch.GetId(), Recipient: "ops@example.com"})
	require.NoError(t, err)
	_, err = chSvc.ListChannelSchemas(uCtx, &emptypb.Empty{})
	require.NoError(t, err)

	// --- NotificationTemplateService ---
	tplRepo := data.NewNotificationTemplateRepo(bCtx, env.entClient)
	tplSvc := NewNotificationTemplateService(bCtx, tplRepo)

	_, err = tplSvc.GetByCode(uCtx, nil)
	assert.Error(t, err)
	_, err = tplSvc.Create(uCtx, nil)
	assert.Error(t, err)
	_, err = tplSvc.Update(uCtx, nil)
	assert.Error(t, err)

	tpl, err := tplSvc.Create(uCtx, &notifyV1.CreateNotificationTemplateRequest{
		Data: &notifyV1.NotificationTemplate{
			Code:            trans.Ptr("welcome"),
			Name:            trans.Ptr("Welcome"),
			TitleTemplate:   trans.Ptr("Hi {{name}}"),
			ContentTemplate: trans.Ptr("Welcome, {{name}}!"),
			IsEnabled:       trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	require.NotZero(t, tpl.GetId())

	tplList, err := tplSvc.List(uCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Len(t, tplList.GetItems(), 1)

	gotTpl, err := tplSvc.Get(uCtx, &notifyV1.GetNotificationTemplateRequest{Id: tpl.GetId()})
	require.NoError(t, err)
	assert.Equal(t, "welcome", gotTpl.GetCode())

	byCode, err := tplSvc.GetByCode(uCtx, &notifyV1.GetNotificationTemplateByCodeRequest{Code: "welcome"})
	require.NoError(t, err)
	assert.Equal(t, tpl.GetId(), byCode.GetId())

	rendered, err := tplSvc.Render(uCtx, &notifyV1.RenderNotificationTemplateRequest{
		Id:        tpl.GetId(),
		Variables: map[string]string{"name": "Alice"},
	})
	require.NoError(t, err)
	assert.Equal(t, "Hi Alice", rendered.GetTitle())
	assert.Equal(t, "Welcome, Alice!", rendered.GetContent())

	// Missing var errors
	_, err = renderTemplate("Hi {{name}}", nil)
	assert.Error(t, err)
	_, err = renderTemplate("Hi {{name}}", map[string]string{"other": "1"})
	assert.Error(t, err)
	out, err := renderTemplate("Keep {{unclosed", map[string]string{"x": "1"})
	require.NoError(t, err)
	assert.Equal(t, "Keep {{unclosed", out)

	_, err = tplSvc.Update(uCtx, &notifyV1.UpdateNotificationTemplateRequest{
		Id:   tpl.GetId(),
		Data: &notifyV1.NotificationTemplate{Name: trans.Ptr("Welcome v2")},
	})
	require.NoError(t, err)

	// --- NotificationRuleService ---
	ruleRepo := data.NewNotificationRuleRepo(bCtx, env.entClient)
	ruleSvc := NewNotificationRuleService(bCtx, ruleRepo, chRepo, fn)

	_, err = ruleSvc.Get(uCtx, nil)
	assert.Error(t, err)
	_, err = ruleSvc.Create(uCtx, nil)
	assert.Error(t, err)
	_, err = ruleSvc.Update(uCtx, nil)
	assert.Error(t, err)
	_, err = ruleSvc.Delete(uCtx, nil)
	assert.Error(t, err)
	_, err = ruleSvc.TestDispatch(uCtx, nil)
	assert.Error(t, err)

	rule, err := ruleSvc.Create(uCtx, &notifyV1.CreateNotificationRuleRequest{
		Data: &notifyV1.NotificationRule{
			EventType: notifyV1.EventType_MONITOR_ALERT.Enum(),
			Channel:   notifyV1.Channel_EMAIL.Enum(),
			IsEnabled: trans.Ptr(true),
		},
	})
	if err != nil {
		// Already seeded by init(): locate existing rule
		rList0, lerr := ruleSvc.List(uCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
		require.NoError(t, lerr)
		for _, r := range rList0.GetItems() {
			if r.GetEventType() == notifyV1.EventType_CHANNEL_TEST_EMAIL {
				rule = r
				break
			}
		}
	}
	require.NotNil(t, rule)

	rList, err := ruleSvc.List(uCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.NotEmpty(t, rList.GetItems())

	_, err = ruleSvc.Get(uCtx, &notifyV1.GetNotificationRuleRequest{Id: rule.GetId()})
	require.NoError(t, err)

	_, err = ruleSvc.Update(uCtx, &notifyV1.UpdateNotificationRuleRequest{
		Id:   rule.GetId(),
		Data: &notifyV1.NotificationRule{IsEnabled: trans.Ptr(true), Channel: notifyV1.Channel_EMAIL.Enum()},
	})
	require.NoError(t, err)

	tdResp, err := ruleSvc.TestDispatch(uCtx, &notifyV1.TestDispatchNotificationRequest{
		Id:     rule.GetId(),
		Target: trans.Ptr("ops@example.com"),
	})
	require.NoError(t, err)
	assert.Equal(t, notifyV1.DeliveryStatus_SENT, tdResp.GetStatus())

	_, err = ruleSvc.Delete(uCtx, &notifyV1.DeleteNotificationRuleRequest{Id: rule.GetId()})
	require.NoError(t, err)
	_, err = tplSvc.Delete(uCtx, &notifyV1.DeleteNotificationTemplateRequest{Id: tpl.GetId()})
	require.NoError(t, err)
	_, err = chSvc.Delete(uCtx, &notifyV1.DeleteNotificationChannelRequest{Id: ch.GetId()})
	require.NoError(t, err)
}
