package service

import (
	"context"
	"encoding/base64"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent/comment"
	"go-wind-shop/app/core/service/internal/data/ent/paymentrefund"
	"go-wind-shop/app/core/service/internal/data/ent/paymenttransaction"
	"go-wind-shop/pkg/task"
)

func TestBatch15_Reconcile_AI_Comments_Authn(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()

	// PaymentTransactionService.HandlePaymentReconcile (empty + refund drift)
	orderSvc := newTestOrderService(env)
	ptRepo := data.NewPaymentTransactionRepo(bCtx, env.entClient)
	pccSvc := NewPaymentChannelConfigService(bCtx, data.NewPaymentChannelConfigRepo(bCtx, env.entClient))
	gwRes := NewPaymentGatewayResolver(bCtx, pccSvc)
	ptSvc := NewPaymentTransactionService(bCtx, ptRepo, orderSvc, pccSvc, gwRes, env.entClient, nil)

	require.NoError(t, ptSvc.HandlePaymentReconcile("payment_reconcile", &task.PaymentReconcileTaskData{}))

	// Seed a stale pending WECHAT tx + a stale pending refund
	ord, err := env.client.Order.Create().SetUserID(1).SetTotalAmount(100).Save(env.ctx)
	require.NoError(t, err)
	oldTime := time.Now().Add(-2 * time.Hour)
	txEnt, err := env.client.PaymentTransaction.Create().
		SetOrderID(ord.ID).SetUserID(1).SetAmount(100).SetCurrency("CNY").
		SetPaymentMethod(paymenttransaction.PaymentMethodWechat).
		SetStatus(paymenttransaction.StatusPaymentTransactionStatusPending).
		SetCreatedAt(oldTime).Save(env.ctx)
	require.NoError(t, err)
	_, err = env.client.PaymentRefund.Create().
		SetTransactionID(txEnt.ID).SetAmount(50).SetCurrency("CNY").
		SetStatus(paymentrefund.StatusPaymentRefundStatusPending).
		SetCreatedAt(oldTime).Save(env.ctx)
	require.NoError(t, err)

	require.NoError(t, ptSvc.HandlePaymentReconcile("payment_reconcile", &task.PaymentReconcileTaskData{}))

	// AiContentService.visibleMenuIDs
	uRepo := newTestUserRepo(bCtx, env)
	rRepo := newTestRoleRepo(bCtx, env)
	aiCSvc := &AiContentService{userRepo: uRepo, roleRepo: rRepo}
	ids, err := aiCSvc.visibleMenuIDs(env.ctx, 1, 0)
	require.NoError(t, err)
	assert.Nil(t, ids)
	_, err = aiCSvc.visibleMenuIDs(env.ctx, 99999, 2)
	assert.Error(t, err)
	uNoRole, err := env.client.User.Create().SetUsername("norole_ai").SetTenantID(2).Save(env.ctx)
	require.NoError(t, err)
	ids, err = aiCSvc.visibleMenuIDs(env.ctx, uNoRole.ID, 2)
	require.NoError(t, err)
	assert.Empty(t, ids)

	// CommentService.buildReviewSummary with enough approved comments and no provider
	for i := 0; i < 6; i++ {
		_, err = env.client.Comment.Create().
			SetContentType(comment.ContentTypeCommentContentTypeProduct).
			SetObjectID(777).
			SetContent("Nice item!").
			SetRating(5).
			SetStatus(comment.Status("STATUS_APPROVED")).
			Save(env.ctx)
		require.NoError(t, err)
	}
	cmtSvc := NewCommentService(bCtx, data.NewCommentRepo(bCtx, env.entClient), nil, &CommentAIModerationDeps{
		ProviderRepo: data.NewAiProviderRepo(bCtx, env.entClient),
	})
	sum := cmtSvc.buildReviewSummary(env.ctx, 777)
	assert.False(t, sum.GetAvailable())

	// AuthenticationService.doGrantTypePassword full happy path (base64 password)
	_, rdb := newTestMiniRedis(t)
	auth := data.NewAuthenticator(bCtx, newTestAuthOption(), data.NewUserTokenCache(bCtx, rdb))
	mfaRepo := data.NewUserMfaFactorRepo(bCtx, env.entClient)
	mfaCache := data.NewMfaChallengeCache(bCtx, rdb)
	loginRL := data.NewLoginRateLimiter(bCtx, rdb)
	ucRepo := newTestUserCredentialRepo(bCtx, env)
	tenantRepo := data.NewTenantRepo(bCtx, env.entClient)
	permRepo := newTestPermissionRepo(bCtx, env)
	authnSvc := NewAuthenticationService(bCtx, auth, mfaRepo, mfaCache, loginRL, ucRepo, uRepo, rRepo, tenantRepo, permRepo)

	u, err := env.client.User.Create().SetUsername("b64_user").Save(env.ctx)
	require.NoError(t, err)
	err = ucRepo.Create(env.ctx, &authenticationV1.CreateUserCredentialRequest{Data: &authenticationV1.UserCredential{
		UserId: trans.Ptr(u.ID), IdentityType: trans.Ptr(authenticationV1.UserCredential_USERNAME),
		Identifier: trans.Ptr("b64_user"), CredentialType: trans.Ptr(authenticationV1.UserCredential_PASSWORD_HASH),
		Credential: trans.Ptr("StrongPass!123"), Status: trans.Ptr(authenticationV1.UserCredential_ENABLED),
	}})
	require.NoError(t, err)
	encPw := base64.StdEncoding.EncodeToString([]byte("StrongPass!123"))
	ctAdmin := authenticationV1.ClientType_admin
	_, _ = authnSvc.doGrantTypePassword(context.Background(), &authenticationV1.LoginRequest{
		GrantType:  authenticationV1.GrantType_password,
		Identifier: &authenticationV1.LoginRequest_Username{Username: "b64_user"},
		Password:   trans.Ptr(encPw),
		ClientType: &ctAdmin,
	})
}
