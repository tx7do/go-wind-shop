package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	appV1 "go-wind-shop/api/gen/go/app/service/v1"
	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	couponV1 "go-wind-shop/api/gen/go/coupon/service/v1"
	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	interactionV1 "go-wind-shop/api/gen/go/interaction/service/v1"
	internalMessageV1 "go-wind-shop/api/gen/go/internal_message/service/v1"
	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
	shippingV1 "go-wind-shop/api/gen/go/shipping/service/v1"
	wishlistV1 "go-wind-shop/api/gen/go/wishlist/service/v1"
	"go-wind-shop/pkg/email"
	"go-wind-shop/pkg/logx"
	"go-wind-shop/pkg/middleware/auth"
)

func newTestAppCtx() *bootstrap.Context {
	return bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "app-svc-test"}, &conf.Bootstrap{}, bLogger.NopLogger())
}

// --- UserProfile & Wishlist ---

type stubAppUserClient struct {
	identityV1.UserServiceClient
	lastUpdate *identityV1.UpdateUserRequest
	listResp   *identityV1.ListUserResponse
}

func (c *stubAppUserClient) Get(_ context.Context, req *identityV1.GetUserRequest, _ ...grpc.CallOption) (*identityV1.User, error) {
	return &identityV1.User{Id: trans.Ptr(req.GetId())}, nil
}
func (c *stubAppUserClient) Update(_ context.Context, req *identityV1.UpdateUserRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastUpdate = req
	return &emptypb.Empty{}, nil
}
func (c *stubAppUserClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.ListUserResponse, error) {
	return c.listResp, nil
}

type stubAppCredClient struct {
	authenticationV1.UserCredentialServiceClient
	lastChange *authenticationV1.ChangeCredentialRequest
}

func (c *stubAppCredClient) ChangeCredential(_ context.Context, req *authenticationV1.ChangeCredentialRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastChange = req
	return &emptypb.Empty{}, nil
}

func TestAppUserProfileService_Coverage(t *testing.T) {
	bctx := newTestAppCtx()
	uClient := &stubAppUserClient{}
	cClient := &stubAppCredClient{}
	svc := NewUserProfileService(bctx, uClient, nil, nil, nil, nil, cClient)
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   42,
		Username: trans.Ptr("alice"),
		TenantId: trans.Ptr(int64(7)),
	})

	// GetUser
	_, err := svc.GetUser(context.Background(), &emptypb.Empty{})
	assert.Error(t, err)
	u, err := svc.GetUser(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, int64(42), u.GetId())

	// UpdateUser strips privileged fields and filters UpdateMask
	_, err = svc.UpdateUser(ctx, nil)
	assert.Error(t, err)
	_, err = svc.UpdateUser(context.Background(), &identityV1.UpdateUserRequest{Data: &identityV1.User{}})
	assert.Error(t, err)
	_, err = svc.UpdateUser(ctx, &identityV1.UpdateUserRequest{
		Id: 999,
		Data: &identityV1.User{
			Id:          trans.Ptr(int64(999)),
			TenantId:    trans.Ptr(int64(0)),
			RoleId:      trans.Ptr(int64(1)),
			RoleIds:     []int64{1},
			Status:      identityV1.User_NORMAL.Enum(),
			Nickname:    trans.Ptr("Alice"),
			OrgUnitId:   trans.Ptr(int64(1)),
			PositionId:  trans.Ptr(int64(1)),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname", "role_ids", "tenant_id"}},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(42), uClient.lastUpdate.GetId())
	assert.Nil(t, uClient.lastUpdate.Data.RoleId)
	assert.Nil(t, uClient.lastUpdate.Data.TenantId)
	assert.Equal(t, []string{"nickname", "updated_by"}, uClient.lastUpdate.UpdateMask.Paths)

	// ChangePassword
	_, err = svc.ChangePassword(context.Background(), &identityV1.ChangePasswordRequest{})
	assert.Error(t, err)
	_, err = svc.ChangePassword(ctx, &identityV1.ChangePasswordRequest{OldPassword: "old", NewPassword: "new"})
	require.NoError(t, err)
	assert.Equal(t, "alice", cClient.lastChange.GetIdentifier())
}

type stubWishlistClient struct {
	wishlistV1.WishlistServiceClient
	lastCreate *wishlistV1.CreateWishlistRequest
}

func (c *stubWishlistClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*wishlistV1.ListWishlistResponse, error) {
	return &wishlistV1.ListWishlistResponse{}, nil
}
func (c *stubWishlistClient) Create(_ context.Context, req *wishlistV1.CreateWishlistRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastCreate = req
	return &emptypb.Empty{}, nil
}
func (c *stubWishlistClient) Delete(_ context.Context, _ *wishlistV1.DeleteWishlistRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestAppWishlistService_Coverage(t *testing.T) {
	bctx := newTestAppCtx()
	cli := &stubWishlistClient{}
	svc := NewWishlistService(bctx, cli)
	ctx := newAuthedCtx(42, 7)

	_, err := svc.List(ctx, &paginationV1.PagingRequest{})
	assert.NoError(t, err)
	_, err = svc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Create(context.Background(), &wishlistV1.CreateWishlistRequest{Data: &wishlistV1.Wishlist{}})
	assert.Error(t, err)
	_, err = svc.Create(ctx, &wishlistV1.CreateWishlistRequest{Data: &wishlistV1.Wishlist{TenantId: trans.Ptr(int64(999))}})
	require.NoError(t, err)
	assert.Equal(t, int64(7), cli.lastCreate.Data.GetTenantId())
	assert.Equal(t, int64(42), cli.lastCreate.Data.GetCreatedBy())
	_, err = svc.Delete(ctx, &wishlistV1.DeleteWishlistRequest{})
	assert.NoError(t, err)
}

// --- Authentication ---

type stubAppAuthClient struct {
	authenticationV1.AuthenticationServiceClient
	lastLogin  *authenticationV1.LoginRequest
	lastLogout *authenticationV1.LogoutRequest
}

func (c *stubAppAuthClient) Login(_ context.Context, req *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	c.lastLogin = req
	return &authenticationV1.LoginResponse{}, nil
}
func (c *stubAppAuthClient) RegisterUser(_ context.Context, _ *authenticationV1.RegisterUserRequest, _ ...grpc.CallOption) (*authenticationV1.RegisterUserResponse, error) {
	return &authenticationV1.RegisterUserResponse{}, nil
}
func (c *stubAppAuthClient) Logout(_ context.Context, req *authenticationV1.LogoutRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastLogout = req
	return &emptypb.Empty{}, nil
}

func TestAppAuthenticationService_Coverage(t *testing.T) {
	bctx := newTestAppCtx()
	aCli := &stubAppAuthClient{}
	uCli := &stubAppUserClient{}
	svc := NewAuthenticationService(bctx, aCli, uCli, &stubAppCredClient{}, nil)
	svc.emailer = email.NewSender(email.Config{}, logx.New(bctx.NewLoggerHelper("test")))
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 9, Jti: trans.Ptr("jti-1")})

	_, err := svc.Login(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Login(ctx, &authenticationV1.LoginRequest{})
	require.NoError(t, err)
	assert.Equal(t, authenticationV1.ClientType_app, aCli.lastLogin.GetClientType())

	_, err = svc.Login(context.Background(), &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType_refresh_token})
	assert.Error(t, err)
	_, err = svc.Login(ctx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType_refresh_token})
	require.NoError(t, err)
	assert.Equal(t, int64(9), aCli.lastLogin.GetUserId())

	_, err = svc.Register(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Register(ctx, &authenticationV1.RegisterUserRequest{})
	assert.NoError(t, err)

	_, err = svc.Logout(context.Background(), &emptypb.Empty{})
	assert.Error(t, err)
	_, err = svc.Logout(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, int64(9), aCli.lastLogout.GetUserId())

	// SendResetCode guards & non-existent user (silent preview)
	_, err = svc.SendResetCode(ctx, nil)
	assert.Error(t, err)
	_, err = svc.SendResetCode(ctx, &appV1.SendResetCodeRequest{Email: "  "})
	assert.Error(t, err)
	resp, err := svc.SendResetCode(ctx, &appV1.SendResetCodeRequest{Email: "nobody@example.com"})
	require.NoError(t, err)
	assert.NotEmpty(t, resp.GetEmailPreview())

	// ResetPassword guards
	_, err = svc.ResetPassword(ctx, nil)
	assert.Error(t, err)
	_, err = svc.ResetPassword(ctx, &appV1.ResetPasswordRequest{Email: "a@b.com"})
	assert.Error(t, err)

	// lookupUsernameByEmail found
	uCli.listResp = &identityV1.ListUserResponse{Items: []*identityV1.User{{Username: trans.Ptr("bob")}}}
	name, ok := svc.lookupUsernameByEmail(ctx, "bob@example.com")
	assert.True(t, ok)
	assert.Equal(t, "bob", name)

	// listUsersByEmailRequest
	q := listUsersByEmailRequest("a@b.com")
	assert.Contains(t, q.GetQuery(), `"email":"a@b.com"`)
	assert.Contains(t, q.GetQuery(), `"tenantId":0`)
}

// --- Catalog / Marketing / Forwarding stubs ---

type stubProductClient struct {
	catalogV1.ProductServiceClient
	lastList *paginationV1.PagingRequest
	getResp  *catalogV1.Product
}

func (c *stubProductClient) List(_ context.Context, req *paginationV1.PagingRequest, _ ...grpc.CallOption) (*catalogV1.ListProductResponse, error) {
	c.lastList = req
	return &catalogV1.ListProductResponse{}, nil
}
func (c *stubProductClient) Get(_ context.Context, _ *catalogV1.GetProductRequest, _ ...grpc.CallOption) (*catalogV1.Product, error) {
	return c.getResp, nil
}
func (c *stubProductClient) SearchProducts(_ context.Context, _ *catalogV1.SearchProductsRequest, _ ...grpc.CallOption) (*catalogV1.SearchProductsResponse, error) {
	return &catalogV1.SearchProductsResponse{}, nil
}
func (c *stubProductClient) SearchProductSuggestions(_ context.Context, _ *catalogV1.SearchProductSuggestionsRequest, _ ...grpc.CallOption) (*catalogV1.SearchProductSuggestionsResponse, error) {
	return &catalogV1.SearchProductSuggestionsResponse{}, nil
}

type stubCategoryClient struct{ catalogV1.CategoryServiceClient }

func (c *stubCategoryClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListCategoryResponse, error) {
	return &catalogV1.ListCategoryResponse{}, nil
}
func (c *stubCategoryClient) Get(context.Context, *catalogV1.GetCategoryRequest, ...grpc.CallOption) (*catalogV1.Category, error) {
	return &catalogV1.Category{}, nil
}

type stubBrandClient struct{ catalogV1.BrandServiceClient }

func (c *stubBrandClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListBrandResponse, error) {
	return &catalogV1.ListBrandResponse{}, nil
}
func (c *stubBrandClient) Get(context.Context, *catalogV1.GetBrandRequest, ...grpc.CallOption) (*catalogV1.Brand, error) {
	return &catalogV1.Brand{}, nil
}

type stubProdAttrClient struct{ catalogV1.ProductAttributeServiceClient }

func (c *stubProdAttrClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListProductAttributeResponse, error) {
	return &catalogV1.ListProductAttributeResponse{}, nil
}
func (c *stubProdAttrClient) Get(context.Context, *catalogV1.GetProductAttributeRequest, ...grpc.CallOption) (*catalogV1.ProductAttribute, error) {
	return &catalogV1.ProductAttribute{}, nil
}

type stubProdAttrValClient struct{ catalogV1.ProductAttributeValueServiceClient }

func (c *stubProdAttrValClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListProductAttributeValueResponse, error) {
	return &catalogV1.ListProductAttributeValueResponse{}, nil
}
func (c *stubProdAttrValClient) Get(context.Context, *catalogV1.GetProductAttributeValueRequest, ...grpc.CallOption) (*catalogV1.ProductAttributeValue, error) {
	return &catalogV1.ProductAttributeValue{}, nil
}

type stubSkuClient struct{ catalogV1.SkuServiceClient }

func (c *stubSkuClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListSkuResponse, error) {
	return &catalogV1.ListSkuResponse{}, nil
}
func (c *stubSkuClient) Get(context.Context, *catalogV1.GetSkuRequest, ...grpc.CallOption) (*catalogV1.Sku, error) {
	return &catalogV1.Sku{}, nil
}

type stubSkuPriceClient struct{ catalogV1.SkuPriceServiceClient }

func (c *stubSkuPriceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListSkuPriceResponse, error) {
	return &catalogV1.ListSkuPriceResponse{}, nil
}
func (c *stubSkuPriceClient) Get(context.Context, *catalogV1.GetSkuPriceRequest, ...grpc.CallOption) (*catalogV1.SkuPrice, error) {
	return &catalogV1.SkuPrice{}, nil
}

type stubSkuAttrComboClient struct{ catalogV1.SkuAttributeCombinationServiceClient }

func (c *stubSkuAttrComboClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListSkuAttributeCombinationResponse, error) {
	return &catalogV1.ListSkuAttributeCombinationResponse{}, nil
}
func (c *stubSkuAttrComboClient) Get(context.Context, *catalogV1.GetSkuAttributeCombinationRequest, ...grpc.CallOption) (*catalogV1.SkuAttributeCombination, error) {
	return &catalogV1.SkuAttributeCombination{}, nil
}

type stubOrderItemClient struct{ orderV1.OrderItemServiceClient }

func (c *stubOrderItemClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*orderV1.ListOrderItemResponse, error) {
	return &orderV1.ListOrderItemResponse{}, nil
}
func (c *stubOrderItemClient) Get(context.Context, *orderV1.GetOrderItemRequest, ...grpc.CallOption) (*orderV1.OrderItem, error) {
	return &orderV1.OrderItem{}, nil
}

type stubShipmentClient struct{ shippingV1.ShipmentServiceClient }

func (c *stubShipmentClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*shippingV1.ListShipmentResponse, error) {
	return &shippingV1.ListShipmentResponse{}, nil
}
func (c *stubShipmentClient) Get(context.Context, *shippingV1.GetShipmentRequest, ...grpc.CallOption) (*shippingV1.Shipment, error) {
	return &shippingV1.Shipment{}, nil
}

type stubPayChannelClient struct{ paymentV1.PaymentChannelConfigServiceClient }

func (c *stubPayChannelClient) ListEnabledChannels(context.Context, *paymentV1.ListEnabledChannelsRequest, ...grpc.CallOption) (*paymentV1.ListEnabledChannelsResponse, error) {
	return &paymentV1.ListEnabledChannelsResponse{}, nil
}

type stubPromoClient struct{ catalogV1.PromotionServiceClient }

func (c *stubPromoClient) ListActivePromotions(context.Context, *catalogV1.ListActivePromotionsRequest, ...grpc.CallOption) (*catalogV1.ListPromotionResponse, error) {
	return &catalogV1.ListPromotionResponse{}, nil
}
func (c *stubPromoClient) QuoteOrderPromotions(context.Context, *catalogV1.QuoteOrderPromotionsRequest, ...grpc.CallOption) (*catalogV1.QuoteOrderPromotionsResponse, error) {
	return &catalogV1.QuoteOrderPromotionsResponse{}, nil
}

type stubCouponTplClient struct{ couponV1.CouponTemplateServiceClient }

func (c *stubCouponTplClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*couponV1.ListCouponTemplateResponse, error) {
	return &couponV1.ListCouponTemplateResponse{}, nil
}

type stubSeckillClient struct{ catalogV1.SeckillActivityServiceClient }

func (c *stubSeckillClient) ListActiveSeckills(context.Context, *catalogV1.ListActiveSeckillsRequest, ...grpc.CallOption) (*catalogV1.ListSeckillActivityResponse, error) {
	return &catalogV1.ListSeckillActivityResponse{}, nil
}

type stubGrouponClient struct{ catalogV1.GrouponActivityServiceClient }

func (c *stubGrouponClient) ListActiveGroupons(context.Context, *catalogV1.ListActiveGrouponsRequest, ...grpc.CallOption) (*catalogV1.ListGrouponActivityResponse, error) {
	return &catalogV1.ListGrouponActivityResponse{}, nil
}
func (c *stubGrouponClient) GetGroup(context.Context, *catalogV1.GetGrouponGroupRequest, ...grpc.CallOption) (*catalogV1.GrouponGroup, error) {
	return &catalogV1.GrouponGroup{}, nil
}
func (c *stubGrouponClient) ListGroups(context.Context, *catalogV1.ListGrouponGroupsRequest, ...grpc.CallOption) (*catalogV1.ListGrouponGroupResponse, error) {
	return &catalogV1.ListGrouponGroupResponse{}, nil
}

type stubInteractionClient struct{ interactionV1.InteractionServiceClient }

func (c *stubInteractionClient) Like(context.Context, *interactionV1.LikeRequest, ...grpc.CallOption) (*interactionV1.LikeResponse, error) {
	return &interactionV1.LikeResponse{}, nil
}
func (c *stubInteractionClient) Unlike(context.Context, *interactionV1.LikeRequest, ...grpc.CallOption) (*interactionV1.LikeResponse, error) {
	return &interactionV1.LikeResponse{}, nil
}
func (c *stubInteractionClient) GetInteractionStatus(context.Context, *interactionV1.GetInteractionStatusRequest, ...grpc.CallOption) (*interactionV1.GetInteractionStatusResponse, error) {
	return &interactionV1.GetInteractionStatusResponse{}, nil
}
func (c *stubInteractionClient) GetCounts(context.Context, *interactionV1.GetCountsRequest, ...grpc.CallOption) (*interactionV1.GetCountsResponse, error) {
	return &interactionV1.GetCountsResponse{}, nil
}

type stubInboxClient struct {
	internalMessageV1.InternalMessageRecipientServiceClient
	lastList   *paginationV1.PagingRequest
	lastRead   *internalMessageV1.MarkNotificationAsReadRequest
	lastDelete *internalMessageV1.DeleteNotificationFromInboxRequest
}

func (c *stubInboxClient) ListUserInbox(_ context.Context, req *paginationV1.PagingRequest, _ ...grpc.CallOption) (*internalMessageV1.ListUserInboxResponse, error) {
	c.lastList = req
	return &internalMessageV1.ListUserInboxResponse{}, nil
}
func (c *stubInboxClient) MarkNotificationAsRead(_ context.Context, req *internalMessageV1.MarkNotificationAsReadRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastRead = req
	return &emptypb.Empty{}, nil
}
func (c *stubInboxClient) DeleteNotificationFromInbox(_ context.Context, req *internalMessageV1.DeleteNotificationFromInboxRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastDelete = req
	return &emptypb.Empty{}, nil
}

func TestAppCatalogAndForwardingServices_Coverage(t *testing.T) {
	bctx := newTestAppCtx()
	ctx := newAuthedCtx(42, 7)

	// ProductService
	pCli := &stubProductClient{getResp: &catalogV1.Product{Status: catalogV1.Product_PRODUCT_STATUS_ACTIVE.Enum()}}
	pSvc := NewProductService(bctx, pCli)
	_, err := pSvc.List(ctx, &paginationV1.PagingRequest{FilteringType: &paginationV1.PagingRequest_Query{Query: `{"status":"DRAFT"}`}})
	require.NoError(t, err)
	assert.Contains(t, pCli.lastList.GetQuery(), "PRODUCT_STATUS_ACTIVE")
	_, err = pSvc.Get(ctx, &catalogV1.GetProductRequest{})
	assert.NoError(t, err)
	pCli.getResp = &catalogV1.Product{Status: catalogV1.Product_PRODUCT_STATUS_DRAFT.Enum()}
	_, err = pSvc.Get(ctx, &catalogV1.GetProductRequest{})
	assert.Error(t, err)
	_, err = pSvc.SearchProducts(ctx, &catalogV1.SearchProductsRequest{})
	assert.NoError(t, err)
	_, err = pSvc.SearchProductSuggestions(ctx, &catalogV1.SearchProductSuggestionsRequest{})
	assert.NoError(t, err)

	// Category / Brand / ProductAttribute / ProductAttributeValue
	catSvc := NewCategoryService(bctx, &stubCategoryClient{})
	_, err = catSvc.List(ctx, &paginationV1.PagingRequest{})
	assert.NoError(t, err)
	_, err = catSvc.Get(ctx, &catalogV1.GetCategoryRequest{})
	assert.NoError(t, err)

	brandSvc := NewBrandService(bctx, &stubBrandClient{})
	_, err = brandSvc.List(ctx, &paginationV1.PagingRequest{})
	assert.NoError(t, err)
	_, err = brandSvc.Get(ctx, &catalogV1.GetBrandRequest{})
	assert.NoError(t, err)

	paSvc := NewProductAttributeService(bctx, &stubProdAttrClient{})
	_, err = paSvc.List(ctx, &paginationV1.PagingRequest{})
	assert.NoError(t, err)
	_, err = paSvc.Get(ctx, &catalogV1.GetProductAttributeRequest{})
	assert.NoError(t, err)

	pavSvc := NewProductAttributeValueService(bctx, &stubProdAttrValClient{})
	_, err = pavSvc.List(ctx, &paginationV1.PagingRequest{})
	assert.NoError(t, err)
	_, err = pavSvc.Get(ctx, &catalogV1.GetProductAttributeValueRequest{})
	assert.NoError(t, err)

	// Sku / SkuPrice / SkuAttributeCombination
	skuSvc := NewSkuService(bctx, &stubSkuClient{})
	_, err = skuSvc.List(ctx, &paginationV1.PagingRequest{})
	assert.NoError(t, err)
	_, err = skuSvc.Get(ctx, &catalogV1.GetSkuRequest{})
	assert.NoError(t, err)

	spSvc := NewSkuPriceService(bctx, &stubSkuPriceClient{})
	_, err = spSvc.List(ctx, &paginationV1.PagingRequest{})
	assert.NoError(t, err)
	_, err = spSvc.Get(ctx, &catalogV1.GetSkuPriceRequest{})
	assert.NoError(t, err)

	sacSvc := NewSkuAttributeCombinationService(bctx, &stubSkuAttrComboClient{})
	_, err = sacSvc.List(ctx, &paginationV1.PagingRequest{})
	assert.NoError(t, err)
	_, err = sacSvc.Get(ctx, &catalogV1.GetSkuAttributeCombinationRequest{})
	assert.NoError(t, err)

	// OrderItem / Shipment / PaymentChannel
	oiSvc := NewOrderItemService(bctx, &stubOrderItemClient{})
	_, err = oiSvc.List(ctx, &paginationV1.PagingRequest{})
	assert.NoError(t, err)
	_, err = oiSvc.Get(ctx, &orderV1.GetOrderItemRequest{})
	assert.NoError(t, err)

	shSvc := NewShipmentService(bctx, &stubShipmentClient{})
	_, err = shSvc.List(ctx, &paginationV1.PagingRequest{})
	assert.NoError(t, err)
	_, err = shSvc.Get(ctx, &shippingV1.GetShipmentRequest{})
	assert.NoError(t, err)

	pcSvc := NewPaymentChannelService(bctx, &stubPayChannelClient{})
	_, err = pcSvc.ListEnabledChannels(ctx, &paymentV1.ListEnabledChannelsRequest{})
	assert.NoError(t, err)

	// Promotion / CouponTemplate / Seckill / Groupon
	promoSvc := NewPromotionService(bctx, &stubPromoClient{})
	_, err = promoSvc.ListActivePromotions(ctx, &catalogV1.ListActivePromotionsRequest{})
	assert.NoError(t, err)
	_, err = promoSvc.QuoteOrderPromotions(context.Background(), &catalogV1.QuoteOrderPromotionsRequest{})
	assert.Error(t, err)
	_, err = promoSvc.QuoteOrderPromotions(ctx, &catalogV1.QuoteOrderPromotionsRequest{})
	assert.NoError(t, err)

	ctSvc := NewCouponTemplateService(bctx, &stubCouponTplClient{})
	_, err = ctSvc.List(ctx, &paginationV1.PagingRequest{})
	assert.NoError(t, err)

	skSvc := NewSeckillService(bctx, &stubSeckillClient{})
	_, err = skSvc.ListActiveSeckills(ctx, &catalogV1.ListActiveSeckillsRequest{})
	assert.NoError(t, err)

	grSvc := NewGrouponService(bctx, &stubGrouponClient{})
	_, err = grSvc.ListActiveGroupons(ctx, &catalogV1.ListActiveGrouponsRequest{})
	assert.NoError(t, err)
	_, err = grSvc.GetGroup(ctx, &catalogV1.GetGrouponGroupRequest{})
	assert.NoError(t, err)
	_, err = grSvc.ListGroups(ctx, &catalogV1.ListGrouponGroupsRequest{})
	assert.NoError(t, err)

	// Interaction
	intSvc := NewInteractionService(bctx, &stubInteractionClient{})
	_, err = intSvc.Like(ctx, &interactionV1.LikeRequest{})
	assert.NoError(t, err)
	_, err = intSvc.Unlike(ctx, &interactionV1.LikeRequest{})
	assert.NoError(t, err)
	_, err = intSvc.GetInteractionStatus(ctx, &interactionV1.GetInteractionStatusRequest{})
	assert.NoError(t, err)
	_, err = intSvc.GetCounts(ctx, &interactionV1.GetCountsRequest{})
	assert.NoError(t, err)

	// InternalMessageRecipient
	inbCli := &stubInboxClient{}
	inbSvc := NewInternalMessageRecipientService(bctx, inbCli)
	_, err = inbSvc.ListUserInbox(context.Background(), &paginationV1.PagingRequest{})
	assert.Error(t, err)
	_, err = inbSvc.ListUserInbox(ctx, &paginationV1.PagingRequest{FilteringType: &paginationV1.PagingRequest_Query{Query: `{invalid`}})
	assert.Error(t, err)
	_, err = inbSvc.ListUserInbox(ctx, &paginationV1.PagingRequest{FilteringType: &paginationV1.PagingRequest_Query{Query: `{"recipientUserId":999}`}})
	require.NoError(t, err)
	assert.Contains(t, inbCli.lastList.GetQuery(), `"recipientUserId":42`)
	_, err = inbSvc.MarkNotificationAsRead(context.Background(), &internalMessageV1.MarkNotificationAsReadRequest{})
	assert.Error(t, err)
	_, err = inbSvc.MarkNotificationAsRead(ctx, &internalMessageV1.MarkNotificationAsReadRequest{UserId: 999})
	require.NoError(t, err)
	assert.Equal(t, int64(42), inbCli.lastRead.GetUserId())
	_, err = inbSvc.DeleteNotificationFromInbox(context.Background(), &internalMessageV1.DeleteNotificationFromInboxRequest{})
	assert.Error(t, err)
	_, err = inbSvc.DeleteNotificationFromInbox(ctx, &internalMessageV1.DeleteNotificationFromInboxRequest{UserId: 999})
	require.NoError(t, err)
	assert.Equal(t, int64(42), inbCli.lastDelete.GetUserId())
}
