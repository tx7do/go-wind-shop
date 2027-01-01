package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	addressV1 "go-wind-shop/api/gen/go/address/service/v1"
	auditV1 "go-wind-shop/api/gen/go/audit/service/v1"
	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	cartV1 "go-wind-shop/api/gen/go/cart/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	configV1 "go-wind-shop/api/gen/go/config/service/v1"
	dictV1 "go-wind-shop/api/gen/go/dict/service/v1"
	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	invoiceV1 "go-wind-shop/api/gen/go/invoice/service/v1"
	wishlistV1 "go-wind-shop/api/gen/go/wishlist/service/v1"
	"go-wind-shop/app/core/service/internal/data"
)

func TestBatch8_CommerceCRUD(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	noPage := &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}

	// CartService
	cartSvc := NewCartService(bCtx, data.NewCartRepo(bCtx, env.entClient))
	_, err := cartSvc.Create(env.ctx, &cartV1.CreateCartRequest{Data: &cartV1.Cart{UserId: trans.Ptr(int64(1))}})
	require.NoError(t, err)
	cList, err := cartSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, cList.GetItems(), 1)
	cartID := cList.GetItems()[0].GetId()
	_, err = cartSvc.Get(env.ctx, &cartV1.GetCartRequest{QueryBy: &cartV1.GetCartRequest_Id{Id: cartID}})
	require.NoError(t, err)
	_, err = cartSvc.Update(env.ctx, &cartV1.UpdateCartRequest{Id: cartID, Data: &cartV1.Cart{UserId: trans.Ptr(int64(1))}})
	require.NoError(t, err)

	// CartItemService
	ciSvc := NewCartItemService(bCtx, data.NewCartItemRepo(bCtx, env.entClient))
	_, err = ciSvc.Create(env.ctx, &cartV1.CreateCartItemRequest{Data: &cartV1.CartItem{CartId: trans.Ptr(cartID), SkuId: trans.Ptr(int64(1)), Quantity: trans.Ptr(int32(2))}})
	require.NoError(t, err)
	ciList, err := ciSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, ciList.GetItems(), 1)
	ciID := ciList.GetItems()[0].GetId()
	_, err = ciSvc.Get(env.ctx, &cartV1.GetCartItemRequest{QueryBy: &cartV1.GetCartItemRequest_Id{Id: ciID}})
	require.NoError(t, err)
	_, err = ciSvc.Update(env.ctx, &cartV1.UpdateCartItemRequest{Id: ciID, Data: &cartV1.CartItem{Quantity: trans.Ptr(int32(3))}})
	require.NoError(t, err)
	_, err = ciSvc.Delete(env.ctx, &cartV1.DeleteCartItemRequest{QueryBy: &cartV1.DeleteCartItemRequest_Id{Id: ciID}})
	require.NoError(t, err)
	_, err = cartSvc.Delete(env.ctx, &cartV1.DeleteCartRequest{QueryBy: &cartV1.DeleteCartRequest_Id{Id: cartID}})
	require.NoError(t, err)

	// WishlistService
	wlSvc := NewWishlistService(bCtx, data.NewWishlistRepo(bCtx, env.entClient))
	_, err = wlSvc.Create(env.ctx, &wishlistV1.CreateWishlistRequest{Data: &wishlistV1.Wishlist{UserId: trans.Ptr(int64(1)), ProductId: trans.Ptr(int64(10))}})
	require.NoError(t, err)
	wlList, err := wlSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, wlList.GetItems(), 1)
	wlID := wlList.GetItems()[0].GetId()
	_, err = wlSvc.Delete(env.ctx, &wishlistV1.DeleteWishlistRequest{QueryBy: &wishlistV1.DeleteWishlistRequest_Id{Id: wlID}})
	require.NoError(t, err)

	// ShippingAddressService
	saSvc := NewShippingAddressService(bCtx, data.NewShippingAddressRepo(bCtx, env.entClient))
	_, err = saSvc.Create(env.ctx, &addressV1.CreateShippingAddressRequest{Data: &addressV1.ShippingAddress{
		UserId: trans.Ptr(int64(1)), RecipientName: trans.Ptr("Alice"), RecipientPhone: trans.Ptr("13800000000"),
		Region: trans.Ptr("CN-SH"), DetailAddress: trans.Ptr("No.1 Rd"),
	}})
	require.NoError(t, err)
	saList, err := saSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, saList.GetItems(), 1)
	saID := saList.GetItems()[0].GetId()
	_, err = saSvc.Get(env.ctx, &addressV1.GetShippingAddressRequest{QueryBy: &addressV1.GetShippingAddressRequest_Id{Id: saID}})
	require.NoError(t, err)
	_, err = saSvc.Update(env.ctx, &addressV1.UpdateShippingAddressRequest{Id: saID, Data: &addressV1.ShippingAddress{Region: trans.Ptr("CN-BJ")}})
	require.NoError(t, err)
	_, err = saSvc.Delete(env.ctx, &addressV1.DeleteShippingAddressRequest{QueryBy: &addressV1.DeleteShippingAddressRequest_Id{Id: saID}})
	require.NoError(t, err)

	// InvoiceService
	invSvc := NewInvoiceService(bCtx, data.NewInvoiceRepo(bCtx, env.entClient))
	_, err = invSvc.Create(env.ctx, &invoiceV1.CreateInvoiceRequest{Data: &invoiceV1.Invoice{
		OrderId: trans.Ptr(int64(1)), UserId: trans.Ptr(int64(1)), Amount: trans.Ptr(int64(1000)),
		Currency: trans.Ptr("CNY"), BuyerName: trans.Ptr("Alice"),
	}})
	require.NoError(t, err)
	invList, err := invSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, invList.GetItems(), 1)
	invID := invList.GetItems()[0].GetId()
	_, err = invSvc.Get(env.ctx, &invoiceV1.GetInvoiceRequest{QueryBy: &invoiceV1.GetInvoiceRequest_Id{Id: invID}})
	require.NoError(t, err)
	_, err = invSvc.Update(env.ctx, &invoiceV1.UpdateInvoiceRequest{Id: invID, Data: &invoiceV1.Invoice{BuyerName: trans.Ptr("Bob")}})
	require.NoError(t, err)
	_, err = invSvc.Delete(env.ctx, &invoiceV1.DeleteInvoiceRequest{QueryBy: &invoiceV1.DeleteInvoiceRequest_Id{Id: invID}})
	require.NoError(t, err)

	// ProductAttribute & Value
	paSvc := NewProductAttributeService(bCtx, data.NewProductAttributeRepo(bCtx, env.entClient, data.NewProductAttributeTranslationRepo(bCtx, env.entClient)))
	_, err = paSvc.Create(env.ctx, &catalogV1.CreateProductAttributeRequest{})
	assert.Error(t, err)
	_, err = paSvc.List(env.ctx, noPage)
	require.NoError(t, err)

	pavSvc := NewProductAttributeValueService(bCtx, data.NewProductAttributeValueRepo(bCtx, env.entClient, data.NewProductAttributeValueTranslationRepo(bCtx, env.entClient)))
	_, err = pavSvc.Create(env.ctx, &catalogV1.CreateProductAttributeValueRequest{})
	assert.Error(t, err)
	_, err = pavSvc.List(env.ctx, noPage)
	require.NoError(t, err)

	sacSvc := NewSkuAttributeCombinationService(bCtx, data.NewSkuAttributeCombinationRepo(bCtx, env.entClient))
	_, err = sacSvc.List(env.ctx, noPage)
	require.NoError(t, err)

	_ = catalogV1.Product_PRODUCT_STATUS_ACTIVE
}

func TestBatch8_PlatformAndAuditCRUD(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	noPage := &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}

	// LanguageService
	langSvc := NewLanguageService(bCtx, data.NewLanguageRepo(bCtx, env.entClient))
	_, err := langSvc.Create(env.ctx, &dictV1.CreateLanguageRequest{})
	assert.Error(t, err)
	_, err = langSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	_, _ = langSvc.Count(env.ctx, noPage)

	// LoginPolicyService
	lpSvc := NewLoginPolicyService(bCtx, data.NewLoginPolicyRepo(bCtx, env.entClient))
	_, err = lpSvc.Create(env.ctx, &authenticationV1.CreateLoginPolicyRequest{})
	assert.Error(t, err)
	_, err = lpSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	_, _ = lpSvc.Count(env.ctx, noPage)

	// ConfigService
	cfgSvc := NewConfigService(bCtx, data.NewConfigRepo(bCtx, env.entClient, nil))
	_, err = cfgSvc.Create(env.ctx, &configV1.CreateConfigRequest{})
	assert.Error(t, err)
	_, err = cfgSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	_, _ = cfgSvc.Count(env.ctx, noPage)

	// Plan / PlanModule / PlanQuota
	planSvc := NewPlanService(bCtx, data.NewPlanRepo(bCtx, env.entClient))
	_, err = planSvc.Create(env.ctx, &identityV1.CreatePlanRequest{})
	assert.Error(t, err)
	_, err = planSvc.List(env.ctx, noPage)
	require.NoError(t, err)

	pmSvc := NewPlanModuleService(bCtx, data.NewPlanModuleRepo(bCtx, env.entClient))
	_, err = pmSvc.Create(env.ctx, &identityV1.CreatePlanModuleRequest{})
	assert.Error(t, err)
	_, err = pmSvc.List(env.ctx, noPage)
	require.NoError(t, err)

	pqSvc := NewPlanQuotaService(bCtx, data.NewPlanQuotaRepo(bCtx, env.entClient))
	_, err = pqSvc.Create(env.ctx, &identityV1.CreatePlanQuotaRequest{})
	assert.Error(t, err)
	_, err = pqSvc.List(env.ctx, noPage)
	require.NoError(t, err)

	// Audit log read-only services
	laSvc := NewLoginAuditLogService(bCtx, data.NewLoginAuditLogRepo(bCtx, env.entClient))
	_, err = laSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	_, err = laSvc.Get(env.ctx, &auditV1.GetLoginAuditLogRequest{QueryBy: &auditV1.GetLoginAuditLogRequest_Id{Id: 1}})
	assert.Error(t, err)

	oaSvc := NewOperationAuditLogService(bCtx, data.NewOperationAuditLogRepo(bCtx, env.entClient))
	_, err = oaSvc.List(env.ctx, noPage)
	require.NoError(t, err)

	paSvc := NewPermissionAuditLogService(bCtx, data.NewPermissionAuditLogRepo(bCtx, env.entClient))
	_, err = paSvc.List(env.ctx, noPage)
	require.NoError(t, err)

	daSvc := NewDataAccessAuditLogService(bCtx, data.NewDataAccessAuditLogRepo(bCtx, env.entClient))
	_, err = daSvc.List(env.ctx, noPage)
	require.NoError(t, err)

	apiAuditSvc := NewApiAuditLogService(bCtx, data.NewApiAuditLogRepo(bCtx, env.entClient), data.NewApiRepo(bCtx, env.entClient))
	_, err = apiAuditSvc.List(env.ctx, noPage)
	require.NoError(t, err)

	peSvc := NewPolicyEvaluationLogService(bCtx, data.NewPolicyEvaluationLogRepo(bCtx, env.entClient))
	_, err = peSvc.List(env.ctx, noPage)
	require.NoError(t, err)
}
