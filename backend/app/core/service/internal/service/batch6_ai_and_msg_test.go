package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	internalMessageV1 "go-wind-shop/api/gen/go/internal_message/service/v1"
	"go-wind-shop/app/core/service/internal/data"
)

func TestAiToolsShop_DefsAndSQL(t *testing.T) {
	defs := shopToolDefs()
	assert.Len(t, defs, 4)

	sqlNoTenant, argsNoTenant := buildSearchProductsSQL("phone", 0, 10)
	assert.Contains(t, sqlNoTenant, "mall_products")
	assert.NotContains(t, sqlNoTenant, "tenant_id")
	assert.Len(t, argsNoTenant, 2)

	sqlTenant, argsTenant := buildSearchProductsSQL("phone", 3, 5)
	assert.Contains(t, sqlTenant, "tenant_id")
	assert.Len(t, argsTenant, 3)

	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	svc := NewAiChatService(
		bCtx,
		data.NewAiConversationRepo(bCtx, env.entClient),
		data.NewAiMessageRepo(bCtx, env.entClient),
		data.NewAiProviderRepo(bCtx, env.entClient),
		data.NewAiUsageLogRepo(bCtx, env.entClient),
		data.NewAiKnowledgeRepo(bCtx, env.entClient),
		data.NewConfigRepo(bCtx, env.entClient, nil),
		env.entClient,
	)

	// Empty keyword / invalid product_id / unknown tool
	out, handled, err := svc.execShopTool(env.ctx, 1, 0, "search_products", `{}`)
	require.NoError(t, err)
	assert.True(t, handled)
	assert.Contains(t, out, "keyword")

	out, handled, err = svc.execShopTool(env.ctx, 1, 0, "get_product_detail", `{"product_id":"bad"}`)
	require.NoError(t, err)
	assert.True(t, handled)
	assert.Contains(t, out, "product_id")

	_, handled, err = svc.execShopTool(env.ctx, 1, 0, "nonexistent_tool", `{}`)
	assert.Error(t, err)
	assert.False(t, handled)

	// queryRowsAsString against SQLite
	rowsStr, err := svc.queryRowsAsString(env.ctx, env.entClient.DB(), "SELECT 1 AS a, 'ok' AS b")
	require.NoError(t, err)
	assert.Contains(t, rowsStr, "a | b")
	assert.Contains(t, rowsStr, "1 | ok")
}

func TestInternalMessageRecipientService_CRUDAndInbox(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	msgRepo := data.NewInternalMessageRepo(bCtx, env.entClient)
	recRepo := data.NewInternalMessageRecipientRepo(bCtx, env.entClient)
	userRepo := newTestUserRepo(bCtx, env)

	svc := NewInternalMessageRecipientService(bCtx, msgRepo, recRepo, userRepo)
	fn := &fakeNotifier{}
	svc.RegisterNotifier(fn)

	_, err := svc.Create(env.ctx, nil)
	assert.Error(t, err)

	u := env.client.User.Create().SetUsername("rec1").SetEmail("rec1@example.com").SetTenantID(0).SaveX(env.ctx)
	msg := env.client.InternalMessage.Create().SetSenderID(u.ID).SetTitle("Inbox Title").SetContent("Inbox Body").SaveX(env.ctx)

	rec, err := svc.Create(env.ctx, &internalMessageV1.CreateInternalMessageRecipientRequest{
		Data: &internalMessageV1.InternalMessageRecipient{
			MessageId:       trans.Ptr(msg.ID),
			RecipientUserId: trans.Ptr(u.ID),
			Status:          internalMessageV1.InternalMessageRecipient_SENT.Enum(),
			Title:           trans.Ptr("Inbox Title"),
			Content:         trans.Ptr("Inbox Body"),
		},
	})
	require.NoError(t, err)
	assert.Equal(t, 1, fn.sent)

	// ListUserInbox with nil req & with user viewer
	inbox, err := svc.ListUserInbox(env.ctx, nil)
	require.NoError(t, err)
	assert.NotEmpty(t, inbox.GetItems())

	uCtx := newUserCtx(u.ID, 0)
	_, err = svc.ListUserInbox(uCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)

	// Invalid query JSON fails closed
	_, err = svc.ListUserInbox(uCtx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_Query{Query: "{bad"},
	})
	assert.Error(t, err)

	// notificationTargetFor
	assert.Equal(t, "rec1@example.com", svc.notificationTargetFor(env.ctx, u.ID))
	assert.Equal(t, "888", svc.notificationTargetFor(env.ctx, 888))

	// Mark read & status & delete
	_, err = svc.MarkNotificationAsRead(env.ctx, &internalMessageV1.MarkNotificationAsReadRequest{
		UserId:       u.ID,
		RecipientIds: []int64{rec.GetId()},
	})
	require.NoError(t, err)

	_, err = svc.MarkNotificationsStatus(env.ctx, &internalMessageV1.MarkNotificationsStatusRequest{
		UserId:       u.ID,
		RecipientIds: []int64{rec.GetId()},
		NewStatus:    internalMessageV1.InternalMessageRecipient_READ,
	})
	require.NoError(t, err)

	_, err = svc.DeleteNotificationFromInbox(env.ctx, &internalMessageV1.DeleteNotificationFromInboxRequest{
		UserId:       u.ID,
		RecipientIds: []int64{rec.GetId()},
	})
	require.NoError(t, err)
}
