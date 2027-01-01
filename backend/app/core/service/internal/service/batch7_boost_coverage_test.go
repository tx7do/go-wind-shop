package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"

	aiV1 "go-wind-shop/api/gen/go/ai/service/v1"
	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	couponV1 "go-wind-shop/api/gen/go/coupon/service/v1"
	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	notifyV1 "go-wind-shop/api/gen/go/notification/service/v1"
	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent/coupontemplate"
	"go-wind-shop/app/core/service/internal/data/ent/usercoupon"
	"go-wind-shop/pkg/constants"
	appViewer "go-wind-shop/pkg/entgo/viewer"

	"github.com/tx7do/go-crud/viewer"
)

func newPlatformAdminViewerCtx(userId, tenantId int64) context.Context {
	v := appViewer.NewUserViewer(userId, tenantId, 0, "", 0)
	_ = v
	return viewer.WithContext(context.Background(), v)
}

func TestAuthenticationService_HelpersAndPaths(t *testing.T) {
	// normalizeLoginVerifyError
	assert.True(t, authenticationV1.IsInvalidPassword(normalizeLoginVerifyError(authenticationV1.ErrorUserNotFound("x"))))
	assert.True(t, authenticationV1.IsInvalidPassword(normalizeLoginVerifyError(authenticationV1.ErrorUserFreeze("x"))))
	assert.True(t, authenticationV1.IsInvalidPassword(normalizeLoginVerifyError(authenticationV1.ErrorInvalidPassword("x"))))
	assert.Equal(t, assert.AnError, normalizeLoginVerifyError(assert.AnError))

	// containsPermission
	assert.True(t, containsPermission([]string{"a", "b"}, "b"))
	assert.False(t, containsPermission([]string{"a"}, "z"))

	// fillAdminFlags
	tp := &authenticationV1.UserTokenPayload{}
	fillAdminFlags(tp, []string{constants.PlatformAdminRoleCode, constants.TenantAdminRoleCode})
	assert.True(t, tp.GetIsPlatformAdmin())
	assert.True(t, tp.GetIsTenantAdmin())

	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	svc := NewAuthenticationService(
		bCtx,
		nil, // authenticator
		data.NewUserMfaFactorRepo(bCtx, env.entClient),
		nil,
		nil,
		newTestUserCredentialRepo(bCtx, env),
		newTestUserRepo(bCtx, env),
		newTestRoleRepo(bCtx, env),
		data.NewTenantRepo(bCtx, env.entClient),
		newTestPermissionRepo(bCtx, env),
	)

	// Invalid grant types
	_, err := svc.Login(env.ctx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType_client_credentials})
	assert.Error(t, err)
	_, err = svc.Login(env.ctx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType(99)})
	assert.Error(t, err)

	// RefreshToken wrong grant type
	_, err = svc.RefreshToken(env.ctx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType_password})
	assert.Error(t, err)

	// Password grant with nonexistent tenant
	_, err = svc.Login(env.ctx, &authenticationV1.LoginRequest{
		GrantType:  authenticationV1.GrantType_password,
		TenantCode: trans.Ptr("no_such_tenant"),
		Identifier: &authenticationV1.LoginRequest_Username{Username: "u"},
		Password:   trans.Ptr("p"),
	})
	assert.Error(t, err)

	// Password grant with nonexistent user
	_, err = svc.Login(env.ctx, &authenticationV1.LoginRequest{
		GrantType:  authenticationV1.GrantType_password,
		Identifier: &authenticationV1.LoginRequest_Username{Username: "ghost"},
		Password:   trans.Ptr("p"),
	})
	assert.Error(t, err)

	// RegisterUser (creates user + credential)
	env.client.Tenant.Create().SetName("T1").SetCode("t1").SaveX(env.ctx)
	regResp, err := svc.RegisterUser(env.ctx, &authenticationV1.RegisterUserRequest{
		Username:   "newbuyer",
		Password:   "Password123!",
		Email:      trans.Ptr("newbuyer@example.com"),
		TenantCode: "t1",
	})
	require.NoError(t, err)
	assert.NotZero(t, regResp.GetUserId())

	// resolveUserAuthority disabled user
	err = svc.resolveUserAuthority(env.ctx, &identityV1.User{Id: trans.Ptr(int64(1)), Status: identityV1.User_DISABLED.Enum()}, &authenticationV1.UserTokenPayload{})
	assert.Error(t, err)

	// authorizeAndEnrichUserTokenPayload with nonexistent tenant
	err = svc.authorizeAndEnrichUserTokenPayload(env.ctx, 1, 999, &authenticationV1.UserTokenPayload{})
	assert.Error(t, err)

	// authorizeAndEnrichUserTokenPayload user with no roles
	err = svc.authorizeAndEnrichUserTokenPayload(env.ctx, regResp.GetUserId(), 0, &authenticationV1.UserTokenPayload{})
	assert.Error(t, err)
}

func TestMfaService_AdditionalBranches(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	factorRepo := data.NewUserMfaFactorRepo(bCtx, env.entClient)
	svc := NewMfaService(bCtx, factorRepo, nil, nil, nil, nil)

	// DisableMFA self invalid credential id
	uCtx := newUserCtx(55, 0)
	_, err := svc.DisableMFA(uCtx, &authenticationV1.DisableMFARequest{CredentialId: trans.Ptr("not-a-num")})
	assert.Error(t, err)
	_, err = svc.DisableMFA(uCtx, &authenticationV1.DisableMFARequest{CredentialId: trans.Ptr("99999")})
	assert.Error(t, err)
	_, err = svc.DisableMFA(uCtx, &authenticationV1.DisableMFARequest{Method: authenticationV1.MFAMethod_MFA_METHOD_UNSPECIFIED.Enum()})
	assert.Error(t, err)

	// RevokeMFADevice not found
	_, err = svc.RevokeMFADevice(uCtx, &authenticationV1.RevokeMFADeviceRequest{CredentialId: "99999"})
	assert.Error(t, err)

	// DisableMFA by method clears enabled factor
	_, err = factorRepo.CreateTotpFactor(env.ctx, 0, 55, "JBSWY3DPEHPK3PXP", "Dev1")
	require.NoError(t, err)
	_, err = svc.DisableMFA(uCtx, &authenticationV1.DisableMFARequest{Method: authenticationV1.MFAMethod_TOTP.Enum()})
	require.NoError(t, err)
}

func TestUserCouponAndOrder_ExtraBranches(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	tmplRepo := data.NewCouponTemplateRepo(bCtx, env.entClient)
	ucRepo := data.NewUserCouponRepo(bCtx, env.entClient)
	ucSvc := NewUserCouponService(bCtx, ucRepo, tmplRepo, env.entClient)

	noPage := &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}

	// CouponTemplate CRUD
	ctSvc := NewCouponTemplateService(bCtx, tmplRepo)
	_, err := ctSvc.Create(env.ctx, &couponV1.CreateCouponTemplateRequest{
		Data: &couponV1.CouponTemplate{
			DiscountType:  couponV1.CouponTemplate_FIXED_AMOUNT.Enum(),
			DiscountValue: trans.Ptr(int64(200)),
			Currency:      trans.Ptr("CNY"),
			Status:        couponV1.CouponTemplate_ACTIVE.Enum(),
			Claimable:     trans.Ptr(false),
		},
	})
	require.NoError(t, err)
	ctList, err := ctSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, ctList.GetItems(), 1)
	ctID := ctList.GetItems()[0].GetId()
	_, err = ctSvc.Get(env.ctx, &couponV1.GetCouponTemplateRequest{QueryBy: &couponV1.GetCouponTemplateRequest_Id{Id: ctID}})
	require.NoError(t, err)
	_, err = ctSvc.Count(env.ctx, noPage)
	require.NoError(t, err)

	// UserCoupon CRUD + Claim guards
	_, err = ucSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	_, err = ucSvc.Count(env.ctx, noPage)
	require.NoError(t, err)
	_, err = ucSvc.Claim(newUserCtx(1, 0), &couponV1.ClaimCouponRequest{CouponTemplateId: ctID})
	assert.Error(t, err) // not claimable

	uc := env.client.UserCoupon.Create().
		SetUserID(1).SetCouponTemplateID(ctID).
		SetStatus(usercoupon.StatusUserCouponStatusUnused).
		SetTenantID(0).SaveX(env.ctx)
	_, err = ucSvc.Get(env.ctx, &couponV1.GetUserCouponRequest{QueryBy: &couponV1.GetUserCouponRequest_Id{Id: uc.ID}})
	require.NoError(t, err)
	_, err = ucSvc.Delete(env.ctx, &couponV1.DeleteUserCouponRequest{QueryBy: &couponV1.DeleteUserCouponRequest_Id{Id: uc.ID}})
	require.NoError(t, err)

	// Inactive template claim error
	inactive := env.client.CouponTemplate.Create().
		SetDiscountType(coupontemplate.DiscountTypeCouponTemplateDiscountTypeFixedAmount).
		SetDiscountValue(100).SetCurrency("CNY").
		SetStatus(coupontemplate.StatusCouponTemplateStatusInactive).
		SetClaimable(true).SetTenantID(0).SaveX(env.ctx)
	_, err = ucSvc.Claim(newUserCtx(1, 0), &couponV1.ClaimCouponRequest{CouponTemplateId: inactive.ID})
	assert.Error(t, err)

	// OrderService extra branches
	orderSvc := newTestOrderService(env)
	_, err = orderSvc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = orderSvc.Update(env.ctx, nil)
	assert.Error(t, err)
	_, err = orderSvc.Get(env.ctx, &orderV1.GetOrderRequest{QueryBy: &orderV1.GetOrderRequest_Id{Id: 99999}})
	assert.Error(t, err)

	// NotificationRuleService extra helpers
	assert.NotEmpty(t, func() string { t1, _ := ruleTestNotificationCopy(1, "EV"); return t1 }())
	ruleSvc := NewNotificationRuleService(bCtx, data.NewNotificationRuleRepo(bCtx, env.entClient), data.NewNotificationChannelRepo(bCtx, env.entClient), &fakeNotifier{})
	_, _, err = ruleSvc.testDispatchTarget(env.ctx, &notifyV1.NotificationRule{Channel: notifyV1.Channel_EMAIL.Enum()}, "")
	assert.Error(t, err)
	tgt, _, err := ruleSvc.testDispatchTarget(env.ctx, &notifyV1.NotificationRule{Channel: notifyV1.Channel_EMAIL.Enum()}, "a@b.com")
	require.NoError(t, err)
	assert.Equal(t, "a@b.com", tgt)

	// AiContentService empty semantic search & platform-only insights guard
	aiContentSvc := NewAiContentService(
		bCtx,
		data.NewAiProviderRepo(bCtx, env.entClient),
		data.NewAiUsageLogRepo(bCtx, env.entClient),
		data.NewAiKnowledgeRepo(bCtx, env.entClient),
		env.entClient,
		data.NewMenuRepo(bCtx, env.entClient),
		newTestRoleRepo(bCtx, env),
		newTestUserRepo(bCtx, env),
	)
	ss, err := aiContentSvc.SemanticSearch(env.ctx, &aiV1.SemanticSearchRequest{Query: "   "})
	require.NoError(t, err)
	assert.Empty(t, ss.GetItems())

	_, err = aiContentSvc.GetSafetyInsights(newUserCtx(2, 5), &aiV1.SafetyInsightsRequest{})
	assert.Error(t, err)

	// NotificationChannelService extra branches
	chSvc := NewNotificationChannelService(bCtx, data.NewNotificationChannelRepo(bCtx, env.entClient), &fakeNotifier{})
	_, err = chSvc.Create(env.ctx, &notifyV1.CreateNotificationChannelRequest{
		Data:     &notifyV1.NotificationChannel{Name: trans.Ptr("Bad"), Type: notifyV1.NotificationChannel_EMAIL.Enum()},
		Settings: trans.Ptr(`{"k":"v"}`),
	})
	assert.Error(t, err)
	_, err = chSvc.ListChannelSchemas(newUserCtx(1, 0), &emptypb.Empty{})
	require.NoError(t, err)

	// StockAlertCrudService / OrderItemService / SkuPriceService
	oiSvc := NewOrderItemService(bCtx, data.NewOrderItemRepo(bCtx, env.entClient))
	_, err = oiSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	_, err = oiSvc.Count(env.ctx, noPage)
	require.NoError(t, err)

	spSvc := NewSkuPriceService(bCtx, data.NewSkuPriceRepo(bCtx, env.entClient))
	_, err = spSvc.List(env.ctx, noPage)
	require.NoError(t, err)

	solSvc := NewStockOpLogService(bCtx, data.NewStockOpLogRepo(bCtx, env.entClient))
	_, err = solSvc.List(env.ctx, noPage)
	require.NoError(t, err)

	_ = catalogV1.Product_PRODUCT_STATUS_ACTIVE
}
