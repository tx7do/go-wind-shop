package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	cartV1 "go-wind-shop/api/gen/go/cart/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	configV1 "go-wind-shop/api/gen/go/config/service/v1"
	dictV1 "go-wind-shop/api/gen/go/dict/service/v1"
	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-shop/api/gen/go/internal_message/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
	"go-wind-shop/pkg/sseevent"
)

func TestBoost2_AllConstructors(t *testing.T) {
	bctx := boostBootstrapCtx()

	assert.NotNil(t, NewAccessKeyService(bctx, nil))
	assert.NotNil(t, NewRouterService(bctx, nil, nil, nil, nil))
	assert.NotNil(t, NewAiAgentService(bctx, nil))
	assert.NotNil(t, NewAiChatService(bctx, nil, nil))
	assert.NotNil(t, NewAiContentService(bctx, nil))
	assert.NotNil(t, NewAiConversationService(bctx, nil))
	assert.NotNil(t, NewAiKnowledgeService(bctx, nil))
	assert.NotNil(t, NewAiMessageService(bctx, nil))
	assert.NotNil(t, NewAiProviderService(bctx, nil))
	assert.NotNil(t, NewAiQueryService(bctx, nil))
	assert.NotNil(t, NewAiUsageLogService(bctx, nil))
	assert.NotNil(t, NewApiAuditLogService(bctx, nil, nil))
	assert.NotNil(t, NewAuthenticationService(bctx, nil, nil, nil))
	assert.NotNil(t, NewBackupArchiveService(bctx, nil, nil))
	assert.NotNil(t, NewBrandService(bctx, nil))
	assert.NotNil(t, NewCartItemService(bctx, nil))
	assert.NotNil(t, NewCartService(bctx, nil))
	assert.NotNil(t, NewCategoryService(bctx, nil))
	assert.NotNil(t, NewCommentService(bctx, nil))
	assert.NotNil(t, NewConfigService(bctx, nil))
	assert.NotNil(t, NewCouponTemplateService(bctx, nil))
	assert.NotNil(t, NewUserCouponService(bctx, nil))
	assert.NotNil(t, NewDataAccessAuditLogService(bctx, nil))
	assert.NotNil(t, NewDictEntryService(bctx, nil))
	assert.NotNil(t, NewDictTypeService(bctx, nil))
	assert.NotNil(t, NewFileService(bctx, nil))
	assert.NotNil(t, NewFileTransferService(bctx, nil, nil))
	assert.NotNil(t, NewGrouponService(bctx, nil))
	assert.NotNil(t, NewInteractionAdminService(bctx, nil))
	assert.NotNil(t, NewInternalMessageCategoryService(bctx, nil))
	assert.NotNil(t, NewInternalMessageRecipientService(bctx, nil, nil))
	assert.NotNil(t, NewInternalMessageService(bctx, nil, nil, nil, nil, nil, authenticationV1.ClientType_admin))
	assert.NotNil(t, NewInvoiceService(bctx, nil))
	assert.NotNil(t, NewLanguageService(bctx, nil))
	assert.NotNil(t, NewLoginAuditLogService(bctx, nil))
	assert.NotNil(t, NewLoginPolicyService(bctx, nil))
	assert.NotNil(t, NewMemberTierService(bctx, nil))
	assert.NotNil(t, NewMenuService(bctx, nil))
	assert.NotNil(t, NewMfaService(bctx, nil))
	assert.NotNil(t, NewMonitorAlertService(bctx, nil))
	assert.NotNil(t, NewNotificationChannelService(bctx, nil))
	assert.NotNil(t, NewNotificationPreferenceService(bctx, nil))
	assert.NotNil(t, NewNotificationRuleService(bctx, nil))
	assert.NotNil(t, NewNotificationService(bctx, nil))
	assert.NotNil(t, NewNotificationTemplateService(bctx, nil))
	assert.NotNil(t, NewOnlineSessionService(bctx, nil))
	assert.NotNil(t, NewOperationAuditLogService(bctx, nil))
	assert.NotNil(t, NewOrderItemService(bctx, nil))
	assert.NotNil(t, NewOrderService(bctx, nil))
	assert.NotNil(t, NewOrgUnitService(bctx, nil, nil))
	assert.NotNil(t, NewPaymentChannelConfigService(bctx, nil))
	assert.NotNil(t, NewPaymentRefundService(bctx, nil))
	assert.NotNil(t, NewPaymentTransactionService(bctx, nil))
	assert.NotNil(t, NewPermissionAuditLogService(bctx, nil))
	assert.NotNil(t, NewPermissionGroupService(bctx, nil, nil))
	assert.NotNil(t, NewPlanModuleService(bctx, nil))
	assert.NotNil(t, NewPlanQuotaService(bctx, nil))
	assert.NotNil(t, NewPlanService(bctx, nil))
	assert.NotNil(t, NewPointsLedgerService(bctx, nil))
	assert.NotNil(t, NewPolicyEvaluationLogService(bctx, nil))
	assert.NotNil(t, NewPositionService(bctx, nil, nil))
	assert.NotNil(t, NewProductAttributeService(bctx, nil))
	assert.NotNil(t, NewProductAttributeValueService(bctx, nil))
	assert.NotNil(t, NewProductService(bctx, nil))
	assert.NotNil(t, NewPromotionService(bctx, nil))
	assert.NotNil(t, NewRoleService(bctx, nil, nil))
	assert.NotNil(t, NewScriptLogService(bctx, nil))
	assert.NotNil(t, NewScriptService(bctx, nil))
	assert.NotNil(t, NewSeckillService(bctx, nil))
	assert.NotNil(t, NewShipmentService(bctx, nil))
	assert.NotNil(t, NewShippingRateService(bctx, nil))
	assert.NotNil(t, NewSkuAttributeCombinationService(bctx, nil))
	assert.NotNil(t, NewSkuPriceService(bctx, nil))
	assert.NotNil(t, NewSkuService(bctx, nil))
	assert.NotNil(t, NewStockAlertService(bctx, nil))
	assert.NotNil(t, NewStockOpLogService(bctx, nil))
	assert.NotNil(t, NewTaskMonitorService(bctx))
	assert.NotNil(t, NewTaskService(bctx, nil))
	assert.NotNil(t, NewTaxRateService(bctx, nil))
	assert.NotNil(t, NewTranslatorService(bctx, nil))
	assert.NotNil(t, NewUserProfileService(bctx, nil, nil, nil, nil, nil, nil))
}

func TestBoost2_CatalogBatchCreateAndAuthCaptcha(t *testing.T) {
	bctx := boostBootstrapCtx()

	// Auth errors on BatchCreate
	_, err := NewProductService(bctx, nil).BatchCreate(context.Background(), &catalogV1.BatchCreateProductsRequest{})
	assert.Error(t, err)
	_, err = NewBrandService(bctx, nil).BatchCreate(context.Background(), &catalogV1.BatchCreateBrandsRequest{})
	assert.Error(t, err)
	_, err = NewCategoryService(bctx, nil).BatchCreate(context.Background(), &catalogV1.BatchCreateCategoriesRequest{})
	assert.Error(t, err)
	_, err = NewProductAttributeService(bctx, nil).BatchCreate(context.Background(), &catalogV1.BatchCreateProductAttributesRequest{})
	assert.Error(t, err)
	_, err = NewProductAttributeValueService(bctx, nil).BatchCreate(context.Background(), &catalogV1.BatchCreateProductAttributeValuesRequest{})
	assert.Error(t, err)

	// AiAgentService SSE helpers
	agentSvc := NewAiAgentService(bctx, nil)
	agentSvc.StartAgentRunSubscriber(nil, nil)
	agentSvc.pushAgentRunFrames(context.Background(), &boostAuthClient{}, sseevent.AgentRunEvent{UserID: 1})

	// AuthenticationService.verifyLoginCaptcha
	authSvc := NewAuthenticationService(bctx, nil, nil, nil)
	require.NoError(t, authSvc.verifyLoginCaptcha(context.Background(), "127.0.0.1", "alice"))

	// AdminPortalService error branches
	portalErr := &AdminPortalService{
		log:               boostLog(),
		roleServiceClient: &boostRoleClient{permIDsErr: errors.New("boom")},
		userServiceClient: &boostUserClient{getResp: &identityV1.User{}},
	}
	_, err = portalErr.GetMyPermissionCode(context.Background(), &emptypb.Empty{})
	assert.Error(t, err)
	_, err = portalErr.GetMyPermissionCode(boostPlatformAdminCtx(), &emptypb.Empty{})
	assert.Error(t, err)
	_, err = portalErr.GetNavigation(context.Background(), &emptypb.Empty{})
	assert.Error(t, err)
	portalErr.userServiceClient = &boostUserClient{getErr: errors.New("user err")}
	_, err = portalErr.GetNavigation(boostPlatformAdminCtx(), &emptypb.Empty{})
	assert.Error(t, err)

	// PermissionGroupService Delete guard
	pgSvc := NewPermissionGroupService(bctx, nil, nil)
	_, err = pgSvc.Delete(boostTenantUserCtx(2, 1), &permissionV1.DeletePermissionGroupRequest{})
	assert.Error(t, err)
}

type boostPortalPermClientErr struct {
	permissionV1.PermissionServiceClient
}

func (c *boostPortalPermClientErr) ListPermissionResources(context.Context, *permissionV1.ListPermissionResourcesRequest, ...grpc.CallOption) (*permissionV1.ListPermissionResourcesResponse, error) {
	return nil, errors.New("perm err")
}

func TestBoost2_PermissionGroupAndPortalExtra(t *testing.T) {
	portal := &AdminPortalService{
		log:                     boostLog(),
		roleServiceClient:       &boostRoleClient{permIDs: []int64{1}},
		permissionServiceClient: &boostPortalPermClientErr{},
	}
	_, err := portal.queryMultipleRolesMenusByRoleIds(context.Background(), []int64{1})
	assert.Error(t, err)

	portal.roleServiceClient = &boostRoleClient{permIDsErr: errors.New("role err")}
	_, err = portal.queryMultipleRolesMenusByRoleIds(context.Background(), []int64{1})
	assert.Error(t, err)

	_ = trans.Ptr(1)
}

type boostCatalogBatchClient struct {
	catalogV1.ProductServiceClient
	catalogV1.BrandServiceClient
	catalogV1.CategoryServiceClient
	catalogV1.ProductAttributeServiceClient
	catalogV1.ProductAttributeValueServiceClient
	catalogV1.SkuPriceServiceClient
	catalogV1.SkuAttributeCombinationServiceClient
}

type boostProdCli struct{ catalogV1.ProductServiceClient }

func (boostProdCli) BatchCreate(context.Context, *catalogV1.BatchCreateProductsRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type boostBrandCli struct{ catalogV1.BrandServiceClient }

func (boostBrandCli) BatchCreate(context.Context, *catalogV1.BatchCreateBrandsRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type boostCatCli struct{ catalogV1.CategoryServiceClient }

func (boostCatCli) BatchCreate(context.Context, *catalogV1.BatchCreateCategoriesRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type boostAttrCli struct{ catalogV1.ProductAttributeServiceClient }

func (boostAttrCli) BatchCreate(context.Context, *catalogV1.BatchCreateProductAttributesRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type boostAttrValCli struct{ catalogV1.ProductAttributeValueServiceClient }

func (boostAttrValCli) BatchCreate(context.Context, *catalogV1.BatchCreateProductAttributeValuesRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type boostSkuPriceCli struct{ catalogV1.SkuPriceServiceClient }

func (boostSkuPriceCli) BatchCreate(context.Context, *catalogV1.BatchCreateSkuPricesRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type boostSkuCombCli struct{ catalogV1.SkuAttributeCombinationServiceClient }

func (boostSkuCombCli) BatchCreate(context.Context, *catalogV1.BatchCreateSkuAttributeCombinationsRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type boostCartItemCli struct{ cartV1.CartItemServiceClient }

func (boostCartItemCli) BatchCreate(context.Context, *cartV1.BatchCreateCartItemsRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type boostPortalPermStepErr struct {
	permissionV1.PermissionServiceClient
	codesErr  error
	hiddenErr error
}

func (c *boostPortalPermStepErr) ListPermissionCodesByIds(context.Context, *permissionV1.ListPermissionCodesByIdsRequest, ...grpc.CallOption) (*permissionV1.ListPermissionCodesByIdsResponse, error) {
	return &permissionV1.ListPermissionCodesByIdsResponse{}, c.codesErr
}
func (c *boostPortalPermStepErr) GetHiddenFieldsByRoleIds(context.Context, *permissionV1.GetHiddenFieldsByRoleIdsRequest, ...grpc.CallOption) (*permissionV1.GetHiddenFieldsByRoleIdsResponse, error) {
	return &permissionV1.GetHiddenFieldsByRoleIdsResponse{}, c.hiddenErr
}

type boostMsgErrClient struct {
	internalMessageV1.InternalMessageServiceClient
	createErr error
}

func (c *boostMsgErrClient) CreateMessage(context.Context, *internalMessageV1.CreateInternalMessageRequest, ...grpc.CallOption) (*internalMessageV1.InternalMessage, error) {
	return nil, c.createErr
}

type boostRecErrClient struct {
	internalMessageV1.InternalMessageRecipientServiceClient
	createErr error
}

func (c *boostRecErrClient) Create(context.Context, *internalMessageV1.CreateInternalMessageRecipientRequest, ...grpc.CallOption) (*internalMessageV1.InternalMessageRecipient, error) {
	return nil, c.createErr
}

type boostAuthErrClient struct {
	authenticationV1.AuthenticationServiceClient
}

func (c *boostAuthErrClient) GetAccessTokens(context.Context, *authenticationV1.GetAccessTokensRequest, ...grpc.CallOption) (*authenticationV1.GetAccessTokensResponse, error) {
	return nil, errors.New("tokens err")
}

func TestBoost3_PushOver85(t *testing.T) {
	bctx := boostBootstrapCtx()
	adminCtx := boostPlatformAdminCtx()

	// TaskMonitorService with non-nil Asynq config (with default & without default)
	cfg1 := &conf.Bootstrap{Server: &conf.Server{Asynq: &conf.Server_Asynq{
		Queues: map[string]int32{"critical": 10, "low": 1},
	}}}
	bctx1 := bootstrap.NewContextWithParam(context.Background(), nil, cfg1, bLogger.NopLogger())
	tm1 := NewTaskMonitorService(bctx1)
	assert.Equal(t, "critical", tm1.queue)

	// Catalog & Cart BatchCreate success paths (including Translations loops)
	_, err := NewProductService(bctx, boostProdCli{}).BatchCreate(adminCtx, &catalogV1.BatchCreateProductsRequest{
		Items: []*catalogV1.Product{{Translations: []*catalogV1.ProductTranslation{{}}}},
	})
	require.NoError(t, err)
	_, err = NewBrandService(bctx, boostBrandCli{}).BatchCreate(adminCtx, &catalogV1.BatchCreateBrandsRequest{
		Items: []*catalogV1.Brand{{Translations: []*catalogV1.BrandTranslation{{}}}},
	})
	require.NoError(t, err)
	_, err = NewCategoryService(bctx, boostCatCli{}).BatchCreate(adminCtx, &catalogV1.BatchCreateCategoriesRequest{
		Items: []*catalogV1.Category{{Translations: []*catalogV1.CategoryTranslation{{}}}},
	})
	require.NoError(t, err)
	_, err = NewProductAttributeService(bctx, boostAttrCli{}).BatchCreate(adminCtx, &catalogV1.BatchCreateProductAttributesRequest{
		Items: []*catalogV1.ProductAttribute{{Translations: []*catalogV1.ProductAttributeTranslation{{}}}},
	})
	require.NoError(t, err)
	_, err = NewProductAttributeValueService(bctx, boostAttrValCli{}).BatchCreate(adminCtx, &catalogV1.BatchCreateProductAttributeValuesRequest{
		Items: []*catalogV1.ProductAttributeValue{{Translations: []*catalogV1.ProductAttributeValueTranslation{{}}}},
	})
	require.NoError(t, err)
	_, err = NewSkuPriceService(bctx, boostSkuPriceCli{}).BatchCreate(adminCtx, &catalogV1.BatchCreateSkuPricesRequest{
		Items: []*catalogV1.SkuPrice{{}},
	})
	require.NoError(t, err)
	_, err = NewSkuAttributeCombinationService(bctx, boostSkuCombCli{}).BatchCreate(adminCtx, &catalogV1.BatchCreateSkuAttributeCombinationsRequest{
		Items: []*catalogV1.SkuAttributeCombination{{}},
	})
	require.NoError(t, err)
	_, err = NewCartItemService(bctx, boostCartItemCli{}).BatchCreate(adminCtx, &cartV1.BatchCreateCartItemsRequest{
		Items: []*cartV1.CartItem{{}},
	})
	require.NoError(t, err)

	// AdminPortalService GetMyPermissionCode step errors
	pSvc := &AdminPortalService{
		log:                     boostLog(),
		roleServiceClient:       &boostRoleClient{permIDs: []int64{1}},
		permissionServiceClient: &boostPortalPermStepErr{codesErr: errors.New("codes err")},
		userServiceClient:       &boostUserClient{getResp: &identityV1.User{Id: trans.Ptr(int64(1))}},
	}
	_, err = pSvc.GetMyPermissionCode(adminCtx, &emptypb.Empty{})
	assert.Error(t, err)

	pSvc.permissionServiceClient = &boostPortalPermStepErr{hiddenErr: errors.New("hidden err")}
	_, err = pSvc.GetMyPermissionCode(adminCtx, &emptypb.Empty{})
	assert.Error(t, err)

	pSvc.userServiceClient = &boostUserClient{getErr: errors.New("user err")}
	_, err = pSvc.GetMyPermissionCode(adminCtx, &emptypb.Empty{})
	assert.Error(t, err)

	// InternalMessageService error paths
	imSvc := &InternalMessageService{
		log:                                   boostLog(),
		internalMessageServiceClient:          &boostMsgErrClient{createErr: errors.New("create err")},
		internalMessageRecipientServiceClient: &boostRecErrClient{createErr: errors.New("rec err")},
		authenticationServiceClient:           &boostAuthErrClient{},
	}
	_, err = imSvc.SendMessage(adminCtx, &internalMessageV1.SendMessageRequest{Title: trans.Ptr("hi")})
	assert.Error(t, err)
	assert.Error(t, imSvc.sendNotification(adminCtx, 1, 2, 1, nil, "t", "c"))
	imSvc.internalMessageRecipientServiceClient = &boostMsgRecipientClient{}
	assert.Error(t, imSvc.sendNotification(adminCtx, 1, 2, 1, nil, "t", "c"))

	// UserService Update error branches
	uSvc := &UserService{
		log:                         boostLog(),
		userServiceClient:           &boostUserClient{getResp: &identityV1.User{Id: trans.Ptr(int64(1))}},
		roleServiceClient:           &boostRoleClient{rolesErr: errors.New("roles err")},
		userCredentialServiceClient: &boostCredClient{resetErr: errors.New("cred err")},
	}
	_, err = uSvc.Update(adminCtx, nil)
	assert.Error(t, err)
	_, err = uSvc.Update(context.Background(), &identityV1.UpdateUserRequest{Data: &identityV1.User{}})
	assert.Error(t, err)
	_, err = uSvc.Update(adminCtx, &identityV1.UpdateUserRequest{Id: 1, Password: trans.Ptr("p"), Data: &identityV1.User{Username: trans.Ptr("u"), RoleIds: []int64{1}}})
	assert.Error(t, err)
	uSvc.userCredentialServiceClient = &boostCredClient{}
	_, err = uSvc.Update(adminCtx, &identityV1.UpdateUserRequest{Id: 1, Data: &identityV1.User{Username: trans.Ptr("u"), RoleIds: []int64{1}}})
	assert.Error(t, err)

	// Easy Delete non-admin / nil guards (push solidly past 85%)
	nonAdmin := boostTenantUserCtx(2, 1)
	_, err = NewConfigService(bctx, nil).Delete(nonAdmin, &configV1.DeleteConfigRequest{})
	assert.Error(t, err)
	_, err = NewFileService(bctx, nil).Delete(nonAdmin, nil)
	assert.Error(t, err)
	_, err = NewLanguageService(bctx, nil).Delete(nonAdmin, &dictV1.DeleteLanguageRequest{})
	assert.Error(t, err)
	_, err = NewLoginPolicyService(bctx, nil).Delete(nonAdmin, &authenticationV1.DeleteLoginPolicyRequest{})
	assert.Error(t, err)
	_, err = NewPlanService(bctx, nil).Delete(nonAdmin, &identityV1.DeletePlanRequest{})
	assert.Error(t, err)
	_, err = NewPlanModuleService(bctx, nil).Delete(nonAdmin, &identityV1.DeletePlanModuleRequest{})
	assert.Error(t, err)
	_, err = NewPlanQuotaService(bctx, nil).Delete(nonAdmin, &identityV1.DeletePlanQuotaRequest{})
	assert.Error(t, err)
	_, err = NewPermissionGroupService(bctx, nil, nil).Delete(nonAdmin, &permissionV1.DeletePermissionGroupRequest{})
	assert.Error(t, err)
}
