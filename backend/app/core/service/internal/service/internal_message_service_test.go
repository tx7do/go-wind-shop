package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	internalMessageV1 "go-wind-shop/api/gen/go/internal_message/service/v1"
	"go-wind-shop/app/core/service/internal/data"
)

func TestInternalMessageService_CRUDAndSend(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	msgRepo := data.NewInternalMessageRepo(bCtx, env.entClient)
	catRepo := data.NewInternalMessageCategoryRepo(bCtx, env.entClient)
	recRepo := data.NewInternalMessageRecipientRepo(bCtx, env.entClient)
	userRepo := newTestUserRepo(bCtx, env)

	svc := NewInternalMessageService(bCtx, msgRepo, catRepo, recRepo, userRepo)
	fn := &fakeNotifier{}
	svc.RegisterNotifier(fn)

	_, err := svc.CreateMessage(env.ctx, &internalMessageV1.CreateInternalMessageRequest{})
	assert.Error(t, err)
	_, err = svc.UpdateMessage(env.ctx, &internalMessageV1.UpdateInternalMessageRequest{})
	assert.Error(t, err)

	u := env.client.User.Create().SetUsername("bob").SetEmail("bob@example.com").SetTenantID(0).SaveX(env.ctx)
	cat := env.client.InternalMessageCategory.Create().SetName("Sys").SetCode("sys").SaveX(env.ctx)

	created, err := svc.CreateMessage(env.ctx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{
			Title:      trans.Ptr("Hello"),
			Content:    trans.Ptr("World"),
			CategoryId: trans.Ptr(cat.ID),
			Status:     internalMessageV1.InternalMessage_PUBLISHED.Enum(),
			Type:       internalMessageV1.InternalMessage_NOTIFICATION.Enum(),
		},
	})
	require.NoError(t, err)
	require.NotZero(t, created.GetId())

	listResp, err := svc.ListMessage(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Len(t, listResp.GetItems(), 1)
	assert.Equal(t, "Sys", listResp.GetItems()[0].GetCategoryName())

	got, err := svc.GetMessage(env.ctx, &internalMessageV1.GetInternalMessageRequest{QueryBy: &internalMessageV1.GetInternalMessageRequest_Id{Id: created.GetId()}})
	require.NoError(t, err)
	assert.Equal(t, "Hello", got.GetTitle())

	_, err = svc.UpdateMessage(env.ctx, &internalMessageV1.UpdateInternalMessageRequest{
		Id: created.GetId(),
		Data: &internalMessageV1.InternalMessage{
			Id:    trans.Ptr(created.GetId()),
			Title: trans.Ptr("Hello v2"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	})
	require.NoError(t, err)

	// SendMessage to single recipient, multiple recipients, and targetAll
	_, err = svc.SendMessage(env.ctx, &internalMessageV1.SendMessageRequest{
		Title:           trans.Ptr("Notice"),
		Content:         "Body",
		CategoryId:      trans.Ptr(cat.ID),
		RecipientUserId: trans.Ptr(u.ID),
		SendUserId:      trans.Ptr(u.ID),
	})
	require.NoError(t, err)
	assert.Equal(t, 1, fn.sent)

	_, err = svc.SendMessage(env.ctx, &internalMessageV1.SendMessageRequest{
		Title:         trans.Ptr("Batch"),
		Content:       "Body",
		TargetUserIds: []int64{u.ID},
	})
	require.NoError(t, err)

	allResp, err := svc.SendMessage(env.ctx, &internalMessageV1.SendMessageRequest{
		Title:     trans.Ptr("All"),
		Content:   "Body",
		TargetAll: trans.Ptr(true),
	})
	require.NoError(t, err)

	// notificationTargetFor fallback
	assert.Equal(t, "bob@example.com", svc.notificationTargetFor(env.ctx, u.ID))
	assert.Equal(t, "999", svc.notificationTargetFor(env.ctx, 999))

	// Revoke & Delete
	_, _ = svc.RevokeMessage(env.ctx, &internalMessageV1.RevokeMessageRequest{MessageId: allResp.GetMessageId(), UserId: u.ID})
	_, err = svc.DeleteMessage(env.ctx, &internalMessageV1.DeleteInternalMessageRequest{QueryBy: &internalMessageV1.DeleteInternalMessageRequest_Id{Id: created.GetId()}})
	require.NoError(t, err)
}
