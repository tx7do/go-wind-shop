package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/timestamppb"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent/order"
)

func TestBatch14_Authn_Payment_Order_Comment_FinalPush(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	_, rdb := newTestMiniRedis(t)
	tokenCache := data.NewUserTokenCache(bCtx, rdb)
	auth := data.NewAuthenticator(bCtx, newTestAuthOption(), tokenCache)
	mfaRepo := data.NewUserMfaFactorRepo(bCtx, env.entClient)
	mfaCache := data.NewMfaChallengeCache(bCtx, rdb)
	loginRL := data.NewLoginRateLimiter(bCtx, rdb)
	ucRepo := newTestUserCredentialRepo(bCtx, env)
	uRepo := newTestUserRepo(bCtx, env)
	roleRepo := newTestRoleRepo(bCtx, env)
	tenantRepo := data.NewTenantRepo(bCtx, env.entClient)
	permRepo := newTestPermissionRepo(bCtx, env)
	authnSvc := NewAuthenticationService(bCtx, auth, mfaRepo, mfaCache, loginRL, ucRepo, uRepo, roleRepo, tenantRepo, permRepo)

	// Seed user + password credential
	u, err := env.client.User.Create().SetUsername("pw_user").Save(env.ctx)
	require.NoError(t, err)
	err = ucRepo.Create(env.ctx, &authenticationV1.CreateUserCredentialRequest{Data: &authenticationV1.UserCredential{
		UserId: trans.Ptr(u.ID), IdentityType: trans.Ptr(authenticationV1.UserCredential_USERNAME),
		Identifier: trans.Ptr("pw_user"), CredentialType: trans.Ptr(authenticationV1.UserCredential_PASSWORD_HASH),
		Credential: trans.Ptr("StrongPass!123"), Status: trans.Ptr(authenticationV1.UserCredential_ENABLED),
	}})
	require.NoError(t, err)

	// doGrantTypePassword error paths + success
	ctAdmin := authenticationV1.ClientType_admin
	_, err = authnSvc.doGrantTypePassword(env.ctx, &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_password, Identifier: &authenticationV1.LoginRequest_Username{Username: "pw_user"}, Password: trans.Ptr("wrong"), ClientType: &ctAdmin,
	})
	assert.Error(t, err)
	_, err = authnSvc.doGrantTypePassword(env.ctx, &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_password, Identifier: &authenticationV1.LoginRequest_Username{Username: "ghost_pw"}, Password: trans.Ptr("x"), ClientType: &ctAdmin,
	})
	assert.Error(t, err)
	loginResp, err := authnSvc.doGrantTypePassword(env.ctx, &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_password, Identifier: &authenticationV1.LoginRequest_Username{Username: "pw_user"}, Password: trans.Ptr("StrongPass!123"), ClientType: &ctAdmin,
	})
	if err == nil && loginResp.GetRefreshToken() != "" {
		// doGrantTypeRefreshToken with valid refresh token
		_, _ = authnSvc.doGrantTypeRefreshToken(env.ctx, &authenticationV1.LoginRequest{
			GrantType: authenticationV1.GrantType_refresh_token, RefreshToken: trans.Ptr(loginResp.GetRefreshToken()), ClientType: &ctAdmin,
		})
	}
	// doGrantTypeRefreshToken error paths
	_, err = authnSvc.doGrantTypeRefreshToken(env.ctx, &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_refresh_token, RefreshToken: trans.Ptr("bad-token"), ClientType: &ctAdmin,
	})
	assert.Error(t, err)

	// PaymentTransactionService.Create error paths + success
	orderSvc := newTestOrderService(env)
	ptRepo := data.NewPaymentTransactionRepo(bCtx, env.entClient)
	ptSvc := NewPaymentTransactionService(bCtx, ptRepo, orderSvc, nil, nil, env.entClient, nil)
	_, err = ptSvc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = ptSvc.Create(env.ctx, &paymentV1.CreatePaymentTransactionRequest{Data: &paymentV1.PaymentTransaction{OrderId: trans.Ptr(int64(99999))}})
	_ = err
	ordEnt, err := env.client.Order.Create().SetUserID(u.ID).SetTotalAmount(500).SetStatus(order.StatusOrderStatusPendingPayment).Save(env.ctx)
	require.NoError(t, err)
	_, err = ptSvc.Create(env.ctx, &paymentV1.CreatePaymentTransactionRequest{Data: &paymentV1.PaymentTransaction{
		OrderId: trans.Ptr(ordEnt.ID), UserId: trans.Ptr(u.ID), Amount: trans.Ptr(int64(500)), Currency: trans.Ptr("CNY"),
		PaymentMethod: trans.Ptr(paymentV1.PaymentMethod_BALANCE), Status: trans.Ptr(paymentV1.PaymentTransaction_PENDING),
	}})
	require.NoError(t, err)

	// OrderService.closeGatewayPendingsBestEffort with no pending gateway tx
	orderSvc.closeGatewayPendingsBestEffort(env.ctx, ordEnt.ID)

	// PaymentRefundService.Create guards
	rfSvc := NewPaymentRefundService(bCtx, data.NewPaymentRefundRepo(bCtx, env.entClient), ptRepo, ptSvc, nil)
	_, err = rfSvc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = rfSvc.Create(env.ctx, &paymentV1.CreatePaymentRefundRequest{Data: &paymentV1.PaymentRefund{}})
	assert.Error(t, err)

	// OrderService.Update invalid transition + Get
	gotOrd, err := orderSvc.Get(env.ctx, &orderV1.GetOrderRequest{QueryBy: &orderV1.GetOrderRequest_Id{Id: ordEnt.ID}})
	require.NoError(t, err)
	assert.Equal(t, ordEnt.ID, gotOrd.GetId())
	_, err = orderSvc.Update(env.ctx, &orderV1.UpdateOrderRequest{Id: ordEnt.ID, Data: &orderV1.Order{Status: trans.Ptr(orderV1.Order_CLOSED)}})
	assert.Error(t, err)

	// comment_moderation with config repo present (default off)
	cfgRepo := data.NewConfigRepo(bCtx, env.entClient, nil)
	cmtSvc := NewCommentService(bCtx, data.NewCommentRepo(bCtx, env.entClient), cfgRepo, nil)
	require.NoError(t, cmtSvc.moderateCommentAI(env.ctx, "hello world"))

	// NotificationChannelService.Create + Update guards
	ncSvc := NewNotificationChannelService(bCtx, data.NewNotificationChannelRepo(bCtx, env.entClient), nil)
	_, err = ncSvc.Create(context.Background(), nil)
	assert.Error(t, err)
	_, err = ncSvc.Update(context.Background(), nil)
	assert.Error(t, err)

	// PaymentGatewayResolver paymentMethodChannels
	_ = paymentMethodChannels(paymentV1.PaymentMethod_WECHAT)
	_ = paymentMethodChannels(paymentV1.PaymentMethod_ALIPAY)
	_ = paymentMethodChannels(paymentV1.PaymentMethod_BALANCE)
	_ = paymentMethodChannels(paymentV1.PaymentMethod_PAYMENT_METHOD_UNSPECIFIED)

	// GrouponService.ListActiveGroupons / CreateGroup guards
	grSvc := NewGrouponService(bCtx, data.NewGrouponActivityRepo(bCtx, env.entClient), env.entClient)
	_, err = grSvc.ListActiveGroupons(env.ctx, nil)
	require.NoError(t, err)
	_ = timestamppb.Now()
	_ = time.Now()
}
