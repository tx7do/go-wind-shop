package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	accesskeyV1 "go-wind-shop/api/gen/go/access_key/service/v1"
	notifyV1 "go-wind-shop/api/gen/go/notification/service/v1"
	"go-wind-shop/app/core/service/internal/data/ent/accesskey"
	appViewer "go-wind-shop/pkg/entgo/viewer"
)

func TestRequireNotificationPlatformContext(t *testing.T) {
	// Missing viewer -> Forbidden
	assert.Error(t, requireNotificationPlatformContext(context.Background(), "notification channels"))

	// Regular tenant user -> Forbidden
	assert.Error(t, requireNotificationPlatformContext(newUserCtx(42, 1), "notification channels"))

	// System viewer -> allowed
	sysCtx := appViewer.NewSystemViewerContext(context.Background())
	assert.NoError(t, requireNotificationPlatformContext(sysCtx, "notification channels"))
}

func TestNotificationServices_Guards(t *testing.T) {
	ctx := context.Background()
	userCtx := newUserCtx(1, 2)

	chSvc := &NotificationChannelService{}
	_, err := chSvc.List(userCtx, nil)
	assert.Error(t, err)
	_, err = chSvc.Get(ctx, nil)
	assert.Error(t, err)
	_, err = chSvc.Get(userCtx, &notifyV1.GetNotificationChannelRequest{Id: 1})
	assert.Error(t, err)
	_, err = chSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = chSvc.Create(userCtx, &notifyV1.CreateNotificationChannelRequest{Data: &notifyV1.NotificationChannel{}})
	assert.Error(t, err)
	_, err = chSvc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = chSvc.Delete(userCtx, &notifyV1.DeleteNotificationChannelRequest{Id: 1})
	assert.Error(t, err)
	_, err = chSvc.SendTestEmail(ctx, nil)
	assert.Error(t, err)
	_, err = chSvc.SendTestEmail(ctx, &notifyV1.SendTestEmailRequest{Id: 1})
	assert.Error(t, err)
	_, err = chSvc.SendTestEmail(userCtx, &notifyV1.SendTestEmailRequest{Id: 1, Recipient: "a@b.com"})
	assert.Error(t, err)

	rSvc := &NotificationRuleService{}
	_, err = rSvc.List(userCtx, nil)
	assert.Error(t, err)
	_, err = rSvc.Get(ctx, nil)
	assert.Error(t, err)
	_, err = rSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = rSvc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = rSvc.Delete(ctx, nil)
	assert.Error(t, err)
	_, err = rSvc.TestDispatch(ctx, nil)
	assert.Error(t, err)
}

func TestAccessKeyService_GuardsAndHelpers(t *testing.T) {
	ctx := context.Background()
	svc := &AccessKeyService{}

	_, err := svc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(ctx, &accesskeyV1.UpdateAccessKeyRequest{Data: &accesskeyV1.AccessKey{}})
	assert.Error(t, err)
	_, err = svc.Delete(ctx, nil)
	assert.Error(t, err)
	_, err = svc.IssueToken(ctx, nil)
	assert.Error(t, err)
	_, err = svc.IssueToken(ctx, &accesskeyV1.IssueTokenRequest{AccessKey: "ak-1"})
	assert.Error(t, err)
	_, err = svc.ResetSecret(ctx, nil)
	assert.Error(t, err)

	ak, err := randomToken(accessKeyPrefix, accessKeyBytes)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(ak, "ak-"))
	assert.Len(t, ak, len("ak-")+accessKeyBytes*2)

	h := hashSecret("sk-test")
	assert.Len(t, h, 64)
	assert.Equal(t, h, hashSecret("sk-test"))

	assert.Nil(t, statusProto(nil))
	off := accesskey.StatusOff
	on := accesskey.StatusOn
	assert.Equal(t, accesskeyV1.AccessKey_OFF, *statusProto(&off))
	assert.Equal(t, accesskeyV1.AccessKey_ON, *statusProto(&on))

	assert.Nil(t, timestampOf(nil))
	zero := time.Time{}
	assert.Nil(t, timestampOf(&zero))
	now := time.Now()
	assert.NotNil(t, timestampOf(&now))
}
