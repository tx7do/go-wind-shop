package data

import (
	"context"
	"testing"

	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"github.com/stretchr/testify/assert"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func newTestBootstrapContext() *bootstrap.Context {
	return bootstrap.NewContext(context.Background(), &conf.AppInfo{
		Name: "admin-service-test",
	})
}

func TestAdminDataConstructors(t *testing.T) {
	ctx := newTestBootstrapContext()

	assert.Equal(t, int32(0), int32(NewClientType())) // authenticationV1.ClientType_admin == 0
	assert.NotNil(t, NewAuthorizer())

	cli, cleanup, err := NewRedisClient(ctx)
	assert.NoError(t, err)
	assert.Nil(t, cli)
	assert.NotNil(t, cleanup)
	cleanup()

	assert.NotNil(t, NewCaptcha(nil))
	assert.Nil(t, NewDiscovery(ctx))
	cfgCtx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "admin-service-test"}, &conf.Bootstrap{}, bLogger.NopLogger())
	assert.NotNil(t, NewMinIoClient(cfgCtx))

	_ = grpc.WithTransportCredentials(insecure.NewCredentials())
}

func TestAdminNewTranslator(t *testing.T) {
	ctx := newTestBootstrapContext()

	t.Setenv("TRANSLATOR_PROVIDER", "")
	t.Setenv("TRANSLATOR_VERSION", "")
	t.Setenv("TRANSLATOR_API_KEY", "")
	assert.NotNil(t, NewTranslator(ctx))

	t.Setenv("TRANSLATOR_PROVIDER", "google")
	t.Setenv("TRANSLATOR_VERSION", "v2")
	t.Setenv("TRANSLATOR_API_KEY", "fake-key")
	assert.NotNil(t, NewTranslator(ctx))

	t.Setenv("TRANSLATOR_PROVIDER", "baidu")
	t.Setenv("BAIDU_TRANSLATE_APP_ID", "app-id")
	t.Setenv("BAIDU_TRANSLATE_SECRET", "secret")
	assert.NotNil(t, NewTranslator(ctx))
}

func TestAdminDataGrpcClients_NilDiscovery(t *testing.T) {
	ctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "admin-service-test"}, &conf.Bootstrap{}, bLogger.NopLogger())

	assert.NotNil(t, NewAuthenticationServiceClient(ctx, nil))
	assert.NotNil(t, NewUserCredentialServiceClient(ctx, nil))
	assert.NotNil(t, NewLoginPolicyServiceClient(ctx, nil))
	assert.NotNil(t, NewUserServiceClient(ctx, nil))
	assert.NotNil(t, NewTenantServiceClient(ctx, nil))
	assert.NotNil(t, NewRoleServiceClient(ctx, nil))
	assert.NotNil(t, NewOrgUnitServiceClient(ctx, nil))
	assert.NotNil(t, NewPositionServiceClient(ctx, nil))
	assert.NotNil(t, NewInternalMessageCategoryServiceClient(ctx, nil))
	assert.NotNil(t, NewInternalMessageServiceClient(ctx, nil))
	assert.NotNil(t, NewInternalMessageRecipientServiceClient(ctx, nil))
	assert.NotNil(t, NewOssServiceClient(ctx, nil))
	assert.NotNil(t, NewFileServiceClient(ctx, nil))
	assert.NotNil(t, NewPermissionGroupServiceClient(ctx, nil))
	assert.NotNil(t, NewPermissionServiceClient(ctx, nil))
	assert.NotNil(t, NewApiServiceClient(ctx, nil))
	assert.NotNil(t, NewMenuServiceClient(ctx, nil))
	assert.NotNil(t, NewPermissionAuditLogServiceClient(ctx, nil))
	assert.NotNil(t, NewPolicyEvaluationLogServiceClient(ctx, nil))
	assert.NotNil(t, NewApiAuditLogServiceClient(ctx, nil))
	assert.NotNil(t, NewDataAccessAuditLogServiceClient(ctx, nil))
	assert.NotNil(t, NewLoginAuditLogServiceClient(ctx, nil))
	assert.NotNil(t, NewOperationAuditLogServiceClient(ctx, nil))
	assert.NotNil(t, NewLanguageServiceClient(ctx, nil))
	assert.NotNil(t, NewTaskServiceClient(ctx, nil))
	assert.NotNil(t, NewBackupArchiveServiceClient(ctx, nil))
	assert.NotNil(t, NewCategoryServiceClient(ctx, nil))
	assert.NotNil(t, NewBrandServiceClient(ctx, nil))
	assert.NotNil(t, NewProductServiceClient(ctx, nil))
	assert.NotNil(t, NewProductAttributeServiceClient(ctx, nil))
	assert.NotNil(t, NewProductAttributeValueServiceClient(ctx, nil))
	assert.NotNil(t, NewSkuServiceClient(ctx, nil))
	assert.NotNil(t, NewSkuPriceServiceClient(ctx, nil))
	assert.NotNil(t, NewSkuAttributeCombinationServiceClient(ctx, nil))
	assert.NotNil(t, NewCartServiceClient(ctx, nil))
	assert.NotNil(t, NewCartItemServiceClient(ctx, nil))
	assert.NotNil(t, NewOrderServiceClient(ctx, nil))
	assert.NotNil(t, NewOrderItemServiceClient(ctx, nil))
	assert.NotNil(t, NewPaymentTransactionServiceClient(ctx, nil))
	assert.NotNil(t, NewPaymentRefundServiceClient(ctx, nil))
	assert.NotNil(t, NewShipmentServiceClient(ctx, nil))
	assert.NotNil(t, NewCouponTemplateServiceClient(ctx, nil))
	assert.NotNil(t, NewPaymentChannelConfigServiceClient(ctx, nil))
	assert.NotNil(t, NewSeckillServiceClient(ctx, nil))
	assert.NotNil(t, NewPointsLedgerServiceClient(ctx, nil))
	assert.NotNil(t, NewGrouponServiceClient(ctx, nil))
	assert.NotNil(t, NewMemberTierServiceClient(ctx, nil))
	assert.NotNil(t, NewPromotionServiceClient(ctx, nil))
	assert.NotNil(t, NewStockOpLogServiceClient(ctx, nil))
	assert.NotNil(t, NewUserCouponServiceClient(ctx, nil))
	assert.NotNil(t, NewShippingRateServiceClient(ctx, nil))
	assert.NotNil(t, NewStockAlertServiceClient(ctx, nil))
	assert.NotNil(t, NewTaxRateServiceClient(ctx, nil))
	assert.NotNil(t, NewCommentServiceClient(ctx, nil))
	assert.NotNil(t, NewInteractionAdminServiceClient(ctx, nil))
	assert.NotNil(t, NewInvoiceServiceClient(ctx, nil))
	assert.NotNil(t, NewNotificationServiceClient(ctx, nil))
	assert.NotNil(t, NewNotificationChannelServiceClient(ctx, nil))
	assert.NotNil(t, NewNotificationRuleServiceClient(ctx, nil))
	assert.NotNil(t, NewNotificationTemplateServiceClient(ctx, nil))
	assert.NotNil(t, NewNotificationPreferenceServiceClient(ctx, nil))
	assert.NotNil(t, NewDictTypeServiceClient(ctx, nil))
	assert.NotNil(t, NewDictEntryServiceClient(ctx, nil))
	assert.NotNil(t, NewConfigServiceClient(ctx, nil))
	assert.NotNil(t, NewAccessKeyServiceClient(ctx, nil))
	assert.NotNil(t, NewOnlineSessionServiceClient(ctx, nil))
	assert.NotNil(t, NewMonitorAlertServiceClient(ctx, nil))
	assert.NotNil(t, NewServerMonitorServiceClient(ctx, nil))
	assert.NotNil(t, NewRedisCacheMonitorServiceClient(ctx, nil))
	assert.NotNil(t, NewAiAgentServiceClient(ctx, nil))
	assert.NotNil(t, NewAiChatServiceClient(ctx, nil))
	assert.NotNil(t, NewAiConversationServiceClient(ctx, nil))
	assert.NotNil(t, NewAiQueryServiceClient(ctx, nil))
	assert.NotNil(t, NewAiUsageLogServiceClient(ctx, nil))
	assert.NotNil(t, NewAiKnowledgeBaseServiceClient(ctx, nil))
	assert.NotNil(t, NewAiMessageServiceClient(ctx, nil))
	assert.NotNil(t, NewAiProviderServiceClient(ctx, nil))
	assert.NotNil(t, NewScriptServiceClient(ctx, nil))
	assert.NotNil(t, NewScriptLogServiceClient(ctx, nil))
	assert.NotNil(t, NewPlanServiceClient(ctx, nil))
	assert.NotNil(t, NewPlanModuleServiceClient(ctx, nil))
	assert.NotNil(t, NewPlanQuotaServiceClient(ctx, nil))
	assert.NotNil(t, NewMFAServiceClient(ctx, nil))
}
