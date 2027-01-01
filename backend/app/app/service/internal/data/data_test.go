package data

import (
	"context"
	"testing"

	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"github.com/stretchr/testify/assert"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
)

func newTestBootstrapContext() *bootstrap.Context {
	return bootstrap.NewContext(context.Background(), &conf.AppInfo{
		Name: "app-service-test",
	})
}

func TestAppDataConstructors(t *testing.T) {
	ctx := newTestBootstrapContext()
	_ = bLogger.NopLogger()

	assert.Equal(t, int32(1), int32(NewClientType())) // authenticationV1.ClientType_app == 1
	assert.NotNil(t, NewAuthorizer())

	cli, cleanup, err := NewRedisClient(ctx)
	assert.NoError(t, err)
	assert.Nil(t, cli)
	assert.NotNil(t, cleanup)
	cleanup()

	assert.Nil(t, NewDiscovery(ctx))
	// NewMinIoClient expects a non-nil config logger; test with empty bootstrap config.
	cfgCtx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "app-service-test"}, &conf.Bootstrap{}, bLogger.NopLogger())
	assert.NotNil(t, NewMinIoClient(cfgCtx))

	cfg := &conf.Bootstrap{
		Server: &conf.Server{
			Rest: &conf.Server_REST{
				Middleware: &conf.Middleware{
					Auth: &conf.Middleware_Auth{
						Key:    "test-secret-key-0123456789abcdef",
						Method: "HS256",
					},
				},
			},
		},
	}
	assert.NotNil(t, NewAuthenticator(cfg))
}

func TestAppDataGrpcClients_NilDiscovery(t *testing.T) {
	ctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "app-service-test"}, &conf.Bootstrap{}, bLogger.NopLogger())

	assert.NotNil(t, NewAuthenticationServiceClient(ctx, nil))
	assert.NotNil(t, NewUserCredentialServiceClient(ctx, nil))
	assert.NotNil(t, NewUserServiceClient(ctx, nil))
	assert.NotNil(t, NewTenantServiceClient(ctx, nil))
	assert.NotNil(t, NewRoleServiceClient(ctx, nil))
	assert.NotNil(t, NewOrgUnitServiceClient(ctx, nil))
	assert.NotNil(t, NewPositionServiceClient(ctx, nil))
	assert.NotNil(t, NewFileServiceClient(ctx, nil))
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
	assert.NotNil(t, NewWishlistServiceClient(ctx, nil))
	assert.NotNil(t, NewOrderServiceClient(ctx, nil))
	assert.NotNil(t, NewOrderItemServiceClient(ctx, nil))
	assert.NotNil(t, NewShippingAddressServiceClient(ctx, nil))
	assert.NotNil(t, NewShipmentServiceClient(ctx, nil))
	assert.NotNil(t, NewInternalMessageRecipientServiceClient(ctx, nil))
	assert.NotNil(t, NewUserCouponServiceClient(ctx, nil))
	assert.NotNil(t, NewCouponTemplateServiceClient(ctx, nil))
	assert.NotNil(t, NewSeckillServiceClient(ctx, nil))
	assert.NotNil(t, NewPointsServiceClient(ctx, nil))
	assert.NotNil(t, NewGrouponServiceClient(ctx, nil))
	assert.NotNil(t, NewMemberTierServiceClient(ctx, nil))
	assert.NotNil(t, NewPromotionServiceClient(ctx, nil))
	assert.NotNil(t, NewPaymentTransactionServiceClient(ctx, nil))
	assert.NotNil(t, NewPaymentChannelConfigServiceClient(ctx, nil))
	assert.NotNil(t, NewPaymentRefundServiceClient(ctx, nil))
	assert.NotNil(t, NewCommentServiceClient(ctx, nil))
	assert.NotNil(t, NewInteractionServiceClient(ctx, nil))
	assert.NotNil(t, NewInvoiceServiceClient(ctx, nil))
	assert.NotNil(t, NewAiChatServiceClient(ctx, nil))
}
