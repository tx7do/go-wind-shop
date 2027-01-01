package service

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	otpTotp "github.com/pquerna/otp/totp"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	accesskeyV1 "go-wind-shop/api/gen/go/access_key/service/v1"
	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	onlineSessionV1 "go-wind-shop/api/gen/go/online_session/service/v1"
	redisCacheV1 "go-wind-shop/api/gen/go/redis_cache/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	appViewer "go-wind-shop/pkg/entgo/viewer"
)

func newTestMiniRedis(t *testing.T) (*miniredis.Miniredis, *redis.Client) {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() {
		_ = rdb.Close()
	})
	return mr, rdb
}

func newTestAuthOption() *authenticationV1.AuthenticatorOption {
	authCfg := &authenticationV1.AuthenticatorOption_Auth{
		Method:              "HS256",
		Key:                 "unit-test-jwt-secret-key-0123456789abcdef",
		AccessTokenExpires:  durationpb.New(time.Hour),
		RefreshTokenExpires: durationpb.New(24 * time.Hour),
	}
	return &authenticationV1.AuthenticatorOption{
		Admin: authCfg,
		App:   authCfg,
	}
}

func TestBatch13_AccessKey_OnlineSession_RedisMonitor_Authn(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	_, rdb := newTestMiniRedis(t)
	sysCtx := appViewer.NewSystemViewerContext(context.Background())
	userCtx := newUserCtx(10, 0)

	tokenCache := data.NewUserTokenCache(bCtx, rdb)
	auth := data.NewAuthenticator(bCtx, newTestAuthOption(), tokenCache)
	akRL := data.NewAccessKeyRateLimiter(bCtx, rdb)

	// AccessKeyService full IssueToken + Update flow
	akSvc := NewAccessKeyService(bCtx, data.NewAccessKeyRepo(bCtx, env.entClient), auth, akRL)
	created, err := akSvc.Create(userCtx, &accesskeyV1.CreateAccessKeyRequest{Data: &accesskeyV1.AccessKey{Name: trans.Ptr("svc-bot")}})
	require.NoError(t, err)
	akID := created.GetData().GetId()
	ak := created.GetData().GetAccessKey()
	sk := created.GetSecret()

	_, err = akSvc.Update(userCtx, nil)
	assert.Error(t, err)
	_, err = akSvc.Update(userCtx, &accesskeyV1.UpdateAccessKeyRequest{Data: &accesskeyV1.AccessKey{}})
	assert.Error(t, err)
	_, err = akSvc.Update(userCtx, &accesskeyV1.UpdateAccessKeyRequest{
		Id: akID, Data: &accesskeyV1.AccessKey{Name: trans.Ptr("svc-bot-2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	_, err = akSvc.IssueToken(context.Background(), nil)
	assert.Error(t, err)
	_, err = akSvc.IssueToken(context.Background(), &accesskeyV1.IssueTokenRequest{AccessKey: ak, Secret: "wrong", ClientIp: trans.Ptr("127.0.0.1")})
	assert.Error(t, err)
	_, err = akSvc.IssueToken(context.Background(), &accesskeyV1.IssueTokenRequest{AccessKey: "ak-nope", Secret: "nope", ClientIp: trans.Ptr("127.0.0.1")})
	assert.Error(t, err)

	tokResp, err := akSvc.IssueToken(context.Background(), &accesskeyV1.IssueTokenRequest{AccessKey: ak, Secret: sk, ClientIp: trans.Ptr("127.0.0.1")})
	require.NoError(t, err)
	assert.NotEmpty(t, tokResp.GetAccessToken())

	// OnlineSessionService with real tokens
	payload := &authenticationV1.UserTokenPayload{UserId: 10, Username: trans.Ptr("alice"), Jti: trans.Ptr("jti-1")}
	_, _, _, err = auth.CreateUserToken(env.ctx, authenticationV1.ClientType_admin, payload)
	require.NoError(t, err)
	recordSessionMetaAt(env.ctx, bCtx.NewLoggerHelper("test"), auth, authenticationV1.ClientType_admin, payload, time.Now().Unix())

	osSvc := NewOnlineSessionService(bCtx, auth)
	sessList, err := osSvc.List(sysCtx, &onlineSessionV1.ListOnlineSessionRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	assert.NotEmpty(t, sessList.GetItems())
	ctAdmin := authenticationV1.ClientType_admin
	mySess, err := osSvc.ListMy(userCtx, &onlineSessionV1.ListMyOnlineSessionRequest{UserId: trans.Ptr(int64(10)), CurrentJti: trans.Ptr("jti-1")})
	require.NoError(t, err)
	assert.NotEmpty(t, mySess.GetItems())
	_, err = osSvc.RevokeMy(userCtx, &onlineSessionV1.RevokeMyOnlineSessionRequest{UserId: trans.Ptr(int64(10)), Jti: trans.Ptr("jti-1"), ClientType: &ctAdmin})
	require.NoError(t, err)
	_, err = osSvc.ForceLogout(sysCtx, &onlineSessionV1.ForceLogoutSessionRequest{UserId: trans.Ptr(int64(10)), Jti: trans.Ptr("jti-1"), ClientType: &ctAdmin})
	require.NoError(t, err)

	// RedisCacheMonitorService against miniredis
	rmSvc := NewRedisCacheMonitorService(bCtx, rdb)
	rmInfo, err := rmSvc.Get(sysCtx, &redisCacheV1.GetRedisCacheMonitorRequest{})
	require.NoError(t, err)
	assert.NotNil(t, rmInfo)

	// AuthenticationService token lifecycle methods
	u, err := env.client.User.Create().SetUsername("auth_life").Save(env.ctx)
	require.NoError(t, err)
	uPayload := &authenticationV1.UserTokenPayload{UserId: u.ID, Username: trans.Ptr("auth_life"), Jti: trans.Ptr("jti-life")}
	aTok, rTok, _, err := auth.CreateUserToken(env.ctx, authenticationV1.ClientType_admin, uPayload)
	require.NoError(t, err)

	loginRL := data.NewLoginRateLimiter(bCtx, rdb)
	mfaRepo := data.NewUserMfaFactorRepo(bCtx, env.entClient)
	mfaCache := data.NewMfaChallengeCache(bCtx, rdb)
	authnSvc := NewAuthenticationService(bCtx, auth, mfaRepo, mfaCache, loginRL, newTestUserCredentialRepo(bCtx, env), newTestUserRepo(bCtx, env), newTestRoleRepo(bCtx, env), data.NewTenantRepo(bCtx, env.entClient), newTestPermissionRepo(bCtx, env))

	vResp, err := authnSvc.ValidateToken(env.ctx, &authenticationV1.ValidateTokenRequest{
		Token: aTok, ClientType: authenticationV1.ClientType_admin, TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	require.NoError(t, err)
	assert.True(t, vResp.GetIsValid())

	_, err = authnSvc.GetAccessTokens(env.ctx, &authenticationV1.GetAccessTokensRequest{UserId: u.ID, ClientType: authenticationV1.ClientType_admin})
	require.NoError(t, err)

	_, err = authnSvc.BlockToken(env.ctx, &authenticationV1.BlockTokenRequest{
		UserId: u.ID, ClientType: authenticationV1.ClientType_admin,
		Target: &authenticationV1.BlockTokenRequest_Token{Token: aTok}, Reason: "test",
		Duration: durationpb.New(time.Hour),
	})
	require.NoError(t, err)
	_, err = authnSvc.UnblockToken(env.ctx, &authenticationV1.UnblockTokenRequest{
		UserId: u.ID, ClientType: authenticationV1.ClientType_admin,
		Target: &authenticationV1.UnblockTokenRequest_Token{Token: aTok},
	})
	require.NoError(t, err)
	_, err = authnSvc.RevokeTokenById(env.ctx, &authenticationV1.RevokeTokenByIdRequest{
		Jti: "jti-life", UserId: trans.Ptr(u.ID), ClientType: &ctAdmin, Reason: "test",
	})
	require.NoError(t, err)

	_, _ = authnSvc.Logout(env.ctx, &authenticationV1.LogoutRequest{UserId: u.ID, ClientType: authenticationV1.ClientType_admin})
	_, _ = authnSvc.doGrantTypeRefreshToken(env.ctx, &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_refresh_token, RefreshToken: trans.Ptr(rTok), ClientType: &ctAdmin,
	})
}

func TestBatch13_MFA_FullFlow_And_UserCouponCart(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	_, rdb := newTestMiniRedis(t)
	t.Setenv("MFA_ENCRYPTION_KEY", "test-mfa-encryption-key-0123456789")

	tokenCache := data.NewUserTokenCache(bCtx, rdb)
	auth := data.NewAuthenticator(bCtx, newTestAuthOption(), tokenCache)
	mfaRepo := data.NewUserMfaFactorRepo(bCtx, env.entClient)
	mfaCache := data.NewMfaChallengeCache(bCtx, rdb)
	loginRL := data.NewLoginRateLimiter(bCtx, rdb)
	uRepo := newTestUserRepo(bCtx, env)
	mfaSvc := NewMfaService(bCtx, mfaRepo, mfaCache, auth, loginRL, uRepo)

	u, err := env.client.User.Create().SetUsername("mfa_user").Save(env.ctx)
	require.NoError(t, err)
	opCtx := newAuthTestCtx(u.ID, 0)

	// StartEnrollMethod
	startResp, err := mfaSvc.StartEnrollMethod(opCtx, &authenticationV1.StartEnrollMethodRequest{Method: authenticationV1.MFAMethod_TOTP})
	require.NoError(t, err)
	opId := startResp.GetOperationId()
	enrollCtx, err := mfaCache.PeekEnrollChallenge(env.ctx, opId)
	require.NoError(t, err)

	// ConfirmEnrollMethod error paths + success
	_, err = mfaSvc.ConfirmEnrollMethod(opCtx, &authenticationV1.ConfirmEnrollMethodRequest{Method: authenticationV1.MFAMethod_SMS})
	assert.Error(t, err)
	_, err = mfaSvc.ConfirmEnrollMethod(opCtx, &authenticationV1.ConfirmEnrollMethodRequest{Method: authenticationV1.MFAMethod_TOTP, OperationId: "bad-op"})
	assert.Error(t, err)
	_, err = mfaSvc.ConfirmEnrollMethod(newAuthTestCtx(999, 0), &authenticationV1.ConfirmEnrollMethodRequest{Method: authenticationV1.MFAMethod_TOTP, OperationId: opId})
	assert.Error(t, err)
	badResp, err := mfaSvc.ConfirmEnrollMethod(opCtx, &authenticationV1.ConfirmEnrollMethodRequest{
		Method: authenticationV1.MFAMethod_TOTP, OperationId: opId,
		Credential: &authenticationV1.ConfirmEnrollMethodRequest_TotpCode{TotpCode: "000000"},
	})
	require.NoError(t, err)
	assert.False(t, badResp.GetSuccess())

	code, err := otpTotp.GenerateCode(enrollCtx.Secret, time.Now())
	require.NoError(t, err)
	okResp, err := mfaSvc.ConfirmEnrollMethod(opCtx, &authenticationV1.ConfirmEnrollMethodRequest{
		Method: authenticationV1.MFAMethod_TOTP, OperationId: opId,
		Credential: &authenticationV1.ConfirmEnrollMethodRequest_TotpCode{TotpCode: code},
		Display:    trans.Ptr("phone"),
	})
	require.NoError(t, err)
	assert.True(t, okResp.GetSuccess())

	// VerifyMFAChallenge error paths + success
	_, err = mfaSvc.VerifyMFAChallenge(context.Background(), &authenticationV1.VerifyMFAChallengeRequest{
		OperationId: "nope", Response: &authenticationV1.VerifyMFAChallengeRequest_TotpCode{TotpCode: "123456"},
	})
	assert.Error(t, err)
	loginOpId, err := mfaCache.SetLoginChallenge(env.ctx, &authenticationV1.UserTokenPayload{UserId: u.ID, Username: trans.Ptr("mfa_user")}, authenticationV1.ClientType_admin)
	require.NoError(t, err)
	_, err = mfaSvc.VerifyMFAChallenge(context.Background(), &authenticationV1.VerifyMFAChallengeRequest{
		OperationId: loginOpId, Response: &authenticationV1.VerifyMFAChallengeRequest_TotpCode{TotpCode: "000000"},
	})
	assert.Error(t, err)
	vCode, err := otpTotp.GenerateCode(enrollCtx.Secret, time.Now())
	require.NoError(t, err)
	loginResp, err := mfaSvc.VerifyMFAChallenge(context.Background(), &authenticationV1.VerifyMFAChallengeRequest{
		OperationId: loginOpId, Response: &authenticationV1.VerifyMFAChallengeRequest_TotpCode{TotpCode: vCode},
	})
	require.NoError(t, err)
	assert.NotEmpty(t, loginResp.GetAccessToken())

	// DisableMFA
	dCode, err := otpTotp.GenerateCode(enrollCtx.Secret, time.Now())
	require.NoError(t, err)
	_, err = mfaSvc.DisableMFA(opCtx, &authenticationV1.DisableMFARequest{
		Method:   authenticationV1.MFAMethod_TOTP.Enum(),
		Verifier: &authenticationV1.DisableMFARequest_TotpCode{TotpCode: dCode},
	})
	require.NoError(t, err)

	// UserCouponService.computeCartPreDiscountTotal
	ucSvc := NewUserCouponService(bCtx, data.NewUserCouponRepo(bCtx, env.entClient), data.NewCouponTemplateRepo(bCtx, env.entClient), env.entClient)
	_, err = ucSvc.computeCartPreDiscountTotal(context.Background())
	assert.Error(t, err)
	tot0, err := ucSvc.computeCartPreDiscountTotal(newUserCtx(55, 0))
	require.NoError(t, err)
	assert.Equal(t, int64(0), tot0)
	cartEnt, err := env.client.Cart.Create().SetUserID(55).SetTenantID(0).Save(env.ctx)
	require.NoError(t, err)
	skuEnt, err := env.client.Sku.Create().SetProductID(1).SetSkuCode("B13-SKU").SetStockQty(10).Save(env.ctx)
	require.NoError(t, err)
	_, err = env.client.SkuPrice.Create().SetSkuID(skuEnt.ID).SetCurrency("CNY").SetAmount("500").Save(env.ctx)
	require.NoError(t, err)
	_, err = env.client.CartItem.Create().SetCartID(cartEnt.ID).SetSkuID(skuEnt.ID).SetQuantity(3).SetTenantID(0).Save(env.ctx)
	require.NoError(t, err)
	tot, err := ucSvc.computeCartPreDiscountTotal(newUserCtx(55, 0))
	require.NoError(t, err)
	assert.Equal(t, int64(1500), tot)
}
