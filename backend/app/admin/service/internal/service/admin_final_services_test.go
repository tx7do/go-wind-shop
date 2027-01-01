package service

import (
	"context"
	"errors"
	"testing"

	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-shop/api/gen/go/internal_message/service/v1"
	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
	shippingV1 "go-wind-shop/api/gen/go/shipping/service/v1"
	"go-wind-shop/pkg/middleware/auth"
)

// --- TenantService ---

type stubTenantCli struct{ identityV1.TenantServiceClient }

func (c *stubTenantCli) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.ListTenantResponse, error) {
	return &identityV1.ListTenantResponse{}, nil
}
func (c *stubTenantCli) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.CountTenantResponse, error) {
	return &identityV1.CountTenantResponse{}, nil
}
func (c *stubTenantCli) Get(context.Context, *identityV1.GetTenantRequest, ...grpc.CallOption) (*identityV1.Tenant, error) {
	return &identityV1.Tenant{}, nil
}
func (c *stubTenantCli) Create(context.Context, *identityV1.CreateTenantRequest, ...grpc.CallOption) (*identityV1.Tenant, error) {
	return &identityV1.Tenant{}, nil
}
func (c *stubTenantCli) Update(context.Context, *identityV1.UpdateTenantRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *stubTenantCli) Delete(context.Context, *identityV1.DeleteTenantRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *stubTenantCli) TenantExists(context.Context, *identityV1.TenantExistsRequest, ...grpc.CallOption) (*identityV1.TenantExistsResponse, error) {
	return &identityV1.TenantExistsResponse{}, nil
}
func (c *stubTenantCli) CreateTenantWithAdminUser(context.Context, *identityV1.CreateTenantWithAdminUserRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *stubTenantCli) GetUsage(context.Context, *identityV1.GetTenantUsageRequest, ...grpc.CallOption) (*identityV1.TenantUsage, error) {
	return &identityV1.TenantUsage{}, nil
}
func (c *stubTenantCli) CleanupData(context.Context, *identityV1.CleanupTenantDataRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

// --- UserService ---

type stubAdminUserCli struct{ identityV1.UserServiceClient }

func (c *stubAdminUserCli) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.ListUserResponse, error) {
	return &identityV1.ListUserResponse{Items: []*identityV1.User{{Id: trans.Ptr(int64(1))}}}, nil
}
func (c *stubAdminUserCli) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.CountUserResponse, error) {
	return &identityV1.CountUserResponse{}, nil
}
func (c *stubAdminUserCli) Get(context.Context, *identityV1.GetUserRequest, ...grpc.CallOption) (*identityV1.User, error) {
	return &identityV1.User{Id: trans.Ptr(int64(1))}, nil
}
func (c *stubAdminUserCli) Create(context.Context, *identityV1.CreateUserRequest, ...grpc.CallOption) (*identityV1.User, error) {
	return &identityV1.User{Id: trans.Ptr(int64(2))}, nil
}
func (c *stubAdminUserCli) Update(context.Context, *identityV1.UpdateUserRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *stubAdminUserCli) Delete(context.Context, *identityV1.DeleteUserRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *stubAdminUserCli) UserExists(context.Context, *identityV1.UserExistsRequest, ...grpc.CallOption) (*identityV1.UserExistsResponse, error) {
	return &identityV1.UserExistsResponse{}, nil
}

type stubAdminRoleCli struct{ permissionV1.RoleServiceClient }

func (c *stubAdminRoleCli) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListRoleResponse, error) {
	return &permissionV1.ListRoleResponse{Items: []*permissionV1.Role{{Id: trans.Ptr(int64(1))}}}, nil
}
func (c *stubAdminRoleCli) ListPermissionIds(context.Context, *permissionV1.ListPermissionIdsRequest, ...grpc.CallOption) (*permissionV1.ListPermissionIdsResponse, error) {
	return &permissionV1.ListPermissionIdsResponse{PermissionIds: []int64{1}}, nil
}
func (c *stubAdminRoleCli) AssignRolesToUser(context.Context, *permissionV1.AssignRolesToUserRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

// --- InternalMessageService ---

type stubIntMsgCli struct{ internalMessageV1.InternalMessageServiceClient }

func (c *stubIntMsgCli) ListMessage(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*internalMessageV1.ListInternalMessageResponse, error) {
	return &internalMessageV1.ListInternalMessageResponse{}, nil
}
func (c *stubIntMsgCli) GetMessage(context.Context, *internalMessageV1.GetInternalMessageRequest, ...grpc.CallOption) (*internalMessageV1.InternalMessage, error) {
	return &internalMessageV1.InternalMessage{Id: trans.Ptr(int64(1))}, nil
}
func (c *stubIntMsgCli) CreateMessage(context.Context, *internalMessageV1.CreateInternalMessageRequest, ...grpc.CallOption) (*internalMessageV1.InternalMessage, error) {
	return &internalMessageV1.InternalMessage{Id: trans.Ptr(int64(1))}, nil
}
func (c *stubIntMsgCli) UpdateMessage(context.Context, *internalMessageV1.UpdateInternalMessageRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *stubIntMsgCli) DeleteMessage(context.Context, *internalMessageV1.DeleteInternalMessageRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *stubIntMsgCli) RevokeMessage(context.Context, *internalMessageV1.RevokeMessageRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubIntMsgCatCli struct{ internalMessageV1.InternalMessageCategoryServiceClient }

type stubIntMsgRecCli struct{ internalMessageV1.InternalMessageRecipientServiceClient }

func (c *stubIntMsgRecCli) Create(context.Context, *internalMessageV1.CreateInternalMessageRecipientRequest, ...grpc.CallOption) (*internalMessageV1.InternalMessageRecipient, error) {
	return &internalMessageV1.InternalMessageRecipient{}, nil
}

type stubMsgAuthCli struct {
	authenticationV1.AuthenticationServiceClient
	valResp *authenticationV1.ValidateTokenResponse
	valErr  error
}

func (c *stubMsgAuthCli) ValidateToken(context.Context, *authenticationV1.ValidateTokenRequest, ...grpc.CallOption) (*authenticationV1.ValidateTokenResponse, error) {
	return c.valResp, c.valErr
}
func (c *stubMsgAuthCli) GetAccessTokens(context.Context, *authenticationV1.GetAccessTokensRequest, ...grpc.CallOption) (*authenticationV1.GetAccessTokensResponse, error) {
	return &authenticationV1.GetAccessTokensResponse{AccessTokens: []string{"s1"}}, nil
}

// --- PermissionService ---

type stubPermCli struct{ permissionV1.PermissionServiceClient }

func (c *stubPermCli) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.CountPermissionResponse, error) {
	return &permissionV1.CountPermissionResponse{Count: 1}, nil
}
func (c *stubPermCli) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListPermissionResponse, error) {
	return &permissionV1.ListPermissionResponse{}, nil
}
func (c *stubPermCli) Get(context.Context, *permissionV1.GetPermissionRequest, ...grpc.CallOption) (*permissionV1.Permission, error) {
	return &permissionV1.Permission{}, nil
}
func (c *stubPermCli) Create(context.Context, *permissionV1.CreatePermissionRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *stubPermCli) Update(context.Context, *permissionV1.UpdatePermissionRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *stubPermCli) Delete(context.Context, *permissionV1.DeletePermissionRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubPermApiCli struct{ permissionV1.ApiServiceClient }

func (c *stubPermApiCli) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.CountApiResponse, error) {
	return &permissionV1.CountApiResponse{Count: 0}, nil
}

type stubPermMenuCli struct{ permissionV1.MenuServiceClient }

func (c *stubPermMenuCli) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.CountMenuResponse, error) {
	return &permissionV1.CountMenuResponse{Count: 0}, nil
}

type stubAdminOrderFullCli struct{ orderV1.OrderServiceClient }

func (c *stubAdminOrderFullCli) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*orderV1.ListOrderResponse, error) {
	return &orderV1.ListOrderResponse{}, nil
}
func (c *stubAdminOrderFullCli) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*orderV1.CountOrderResponse, error) {
	return &orderV1.CountOrderResponse{}, nil
}
func (c *stubAdminOrderFullCli) Get(context.Context, *orderV1.GetOrderRequest, ...grpc.CallOption) (*orderV1.Order, error) {
	return &orderV1.Order{}, nil
}
func (c *stubAdminOrderFullCli) Delete(context.Context, *orderV1.DeleteOrderRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubAdminPayTxFullCli struct{ paymentV1.PaymentTransactionServiceClient }

func (c *stubAdminPayTxFullCli) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*paymentV1.ListPaymentTransactionResponse, error) {
	return &paymentV1.ListPaymentTransactionResponse{}, nil
}
func (c *stubAdminPayTxFullCli) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*paymentV1.CountPaymentTransactionResponse, error) {
	return &paymentV1.CountPaymentTransactionResponse{}, nil
}
func (c *stubAdminPayTxFullCli) Get(context.Context, *paymentV1.GetPaymentTransactionRequest, ...grpc.CallOption) (*paymentV1.PaymentTransaction, error) {
	return &paymentV1.PaymentTransaction{}, nil
}
func (c *stubAdminPayTxFullCli) Delete(context.Context, *paymentV1.DeletePaymentTransactionRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubAdminShipmentFullCli struct{ shippingV1.ShipmentServiceClient }

func (c *stubAdminShipmentFullCli) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*shippingV1.ListShipmentResponse, error) {
	return &shippingV1.ListShipmentResponse{}, nil
}
func (c *stubAdminShipmentFullCli) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*shippingV1.CountShipmentResponse, error) {
	return &shippingV1.CountShipmentResponse{}, nil
}
func (c *stubAdminShipmentFullCli) Get(context.Context, *shippingV1.GetShipmentRequest, ...grpc.CallOption) (*shippingV1.Shipment, error) {
	return &shippingV1.Shipment{}, nil
}
func (c *stubAdminShipmentFullCli) Delete(context.Context, *shippingV1.DeleteShipmentRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubApiSvcFullCli struct{ permissionV1.ApiServiceClient }

func (c *stubApiSvcFullCli) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.CountApiResponse, error) {
	return &permissionV1.CountApiResponse{Count: 1}, nil
}
func (c *stubApiSvcFullCli) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListApiResponse, error) {
	return &permissionV1.ListApiResponse{}, nil
}
func (c *stubApiSvcFullCli) Get(context.Context, *permissionV1.GetApiRequest, ...grpc.CallOption) (*permissionV1.Api, error) {
	return &permissionV1.Api{}, nil
}
func (c *stubApiSvcFullCli) Create(context.Context, *permissionV1.CreateApiRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *stubApiSvcFullCli) Update(context.Context, *permissionV1.UpdateApiRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *stubApiSvcFullCli) Delete(context.Context, *permissionV1.DeleteApiRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *stubApiSvcFullCli) Truncate(context.Context, *emptypb.Empty, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *stubApiSvcFullCli) SyncApis(context.Context, *permissionV1.SyncApisRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubRouteWalker struct{}

func (w *stubRouteWalker) WalkRoute(fn http.WalkRouteFunc) error {
	return fn(http.RouteInfo{Method: "GET", Path: "/test"})
}

func TestAdminApiService_Coverage(t *testing.T) {
	bctx, ctx, unauthCtx := newGenAdminCtx()
	svc := NewApiService(bctx, &stubApiSvcFullCli{})
	svc.RegisterRouteWalker(&stubRouteWalker{})

	_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
	_, _ = svc.Get(ctx, &permissionV1.GetApiRequest{})
	_, err := svc.Create(unauthCtx, &permissionV1.CreateApiRequest{})
	assert.Error(t, err)
	_, err = svc.Create(ctx, &permissionV1.CreateApiRequest{})
	assert.Error(t, err)
	_, err = svc.Create(ctx, &permissionV1.CreateApiRequest{Data: &permissionV1.Api{}})
	assert.NoError(t, err)
	_, err = svc.Update(ctx, &permissionV1.UpdateApiRequest{})
	assert.Error(t, err)
	_, err = svc.Update(ctx, &permissionV1.UpdateApiRequest{Id: 1, Data: &permissionV1.Api{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"path"}}})
	assert.NoError(t, err)
	_, _ = svc.Delete(ctx, &permissionV1.DeleteApiRequest{})
	_, _ = svc.GetWalkRouteData(ctx, &emptypb.Empty{})
	_, err = svc.SyncApis(unauthCtx, &emptypb.Empty{})
	assert.Error(t, err)
	_, err = svc.SyncApis(ctx, &emptypb.Empty{})
	assert.NoError(t, err)
}

type stubPortalUserCli struct{ identityV1.UserServiceClient }

func (c *stubPortalUserCli) Get(context.Context, *identityV1.GetUserRequest, ...grpc.CallOption) (*identityV1.User, error) {
	return &identityV1.User{Id: trans.Ptr(int64(1)), RoleIds: []int64{1}}, nil
}

type stubPortalPermCli struct{ permissionV1.PermissionServiceClient }

func (c *stubPortalPermCli) ListPermissionResources(context.Context, *permissionV1.ListPermissionResourcesRequest, ...grpc.CallOption) (*permissionV1.ListPermissionResourcesResponse, error) {
	return &permissionV1.ListPermissionResourcesResponse{
		Resources: map[int32]*permissionV1.PermissionResourceIds{
			int32(permissionV1.ListPermissionResourcesRequest_MENU.Number()): {Ids: []int64{1, 2}},
		},
	}, nil
}
func (c *stubPortalPermCli) ListPermissionCodesByIds(context.Context, *permissionV1.ListPermissionCodesByIdsRequest, ...grpc.CallOption) (*permissionV1.ListPermissionCodesByIdsResponse, error) {
	return &permissionV1.ListPermissionCodesByIdsResponse{}, nil
}
func (c *stubPortalPermCli) GetHiddenFieldsByRoleIds(context.Context, *permissionV1.GetHiddenFieldsByRoleIdsRequest, ...grpc.CallOption) (*permissionV1.GetHiddenFieldsByRoleIdsResponse, error) {
	return &permissionV1.GetHiddenFieldsByRoleIdsResponse{}, nil
}

type stubPortalMenuCli struct{ permissionV1.MenuServiceClient }

func (c *stubPortalMenuCli) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListMenuResponse, error) {
	return &permissionV1.ListMenuResponse{
		Items: []*permissionV1.Menu{
			{
				Id:     trans.Ptr(int64(1)),
				Name:   trans.Ptr("Home"),
				Path:   trans.Ptr("/home"),
				Type:   permissionV1.Menu_MENU.Enum(),
				Status: permissionV1.Menu_ON.Enum(),
				Meta:   &permissionV1.MenuMeta{Title: trans.Ptr("Home")},
			},
			{
				Id:       trans.Ptr(int64(2)),
				ParentId: trans.Ptr(int64(1)),
				Name:     trans.Ptr("Child"),
				Path:     trans.Ptr("/child"),
				Type:     permissionV1.Menu_MENU.Enum(),
				Status:   permissionV1.Menu_ON.Enum(),
			},
		},
	}, nil
}

func TestAdminPortalService_Coverage(t *testing.T) {
	bctx, ctx, unauthCtx := newGenAdminCtx()
	svc := NewRouterService(bctx, &stubPortalMenuCli{}, &stubPortalPermCli{}, &stubAdminRoleCli{}, &stubPortalUserCli{})

	_, err := svc.GetMyPermissionCode(unauthCtx, &emptypb.Empty{})
	assert.Error(t, err)
	codes, err := svc.GetMyPermissionCode(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.NotNil(t, codes)

	_, err = svc.GetNavigation(unauthCtx, &emptypb.Empty{})
	assert.Error(t, err)
	nav, err := svc.GetNavigation(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.NotNil(t, nav)

	_, err = svc.GetInitialContext(unauthCtx, &emptypb.Empty{})
	assert.Error(t, err)
	ic, err := svc.GetInitialContext(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.NotNil(t, ic)
}

// --- Tests ---

func TestAdminTenantUserPermissionMessage_Coverage(t *testing.T) {
	bctx, ctx, unauthCtx := newGenAdminCtx()

	// TenantService
	tSvc := NewTenantService(bctx, &stubAdminUserCli{}, &stubAdminCredClient{}, &stubTenantCli{}, &stubAdminRoleCli{})
	_, _ = tSvc.List(ctx, &paginationV1.PagingRequest{})
	_, _ = tSvc.Count(ctx, &paginationV1.PagingRequest{})
	_, _ = tSvc.Get(ctx, &identityV1.GetTenantRequest{})
	_, err := tSvc.Create(ctx, &identityV1.CreateTenantRequest{})
	assert.Error(t, err)
	_, err = tSvc.Create(ctx, &identityV1.CreateTenantRequest{Data: &identityV1.Tenant{}})
	assert.NoError(t, err)
	_, err = tSvc.Update(ctx, &identityV1.UpdateTenantRequest{})
	assert.Error(t, err)
	_, err = tSvc.Update(ctx, &identityV1.UpdateTenantRequest{Id: 1, Data: &identityV1.Tenant{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	assert.NoError(t, err)
	_, _ = tSvc.Delete(ctx, &identityV1.DeleteTenantRequest{})
	_, _ = tSvc.TenantExists(ctx, &identityV1.TenantExistsRequest{})
	_, _ = tSvc.CreateTenantWithAdminUser(ctx, &identityV1.CreateTenantWithAdminUserRequest{})
	_, _ = tSvc.GetUsage(ctx, &identityV1.GetTenantUsageRequest{})
	_, _ = tSvc.CleanupData(ctx, &identityV1.CleanupTenantDataRequest{})

	// UserService
	uSvc := NewUserService(bctx, &stubAdminUserCli{}, &stubTenantCli{}, nil, nil, &stubAdminRoleCli{}, &stubAdminCredClient{})
	_, _ = uSvc.List(ctx, &paginationV1.PagingRequest{})
	_, _ = uSvc.Count(ctx, &paginationV1.PagingRequest{})
	_, _ = uSvc.Get(ctx, &identityV1.GetUserRequest{})
	_, err = uSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = uSvc.Create(unauthCtx, &identityV1.CreateUserRequest{Data: &identityV1.User{}})
	assert.Error(t, err)
	_, err = uSvc.Create(ctx, &identityV1.CreateUserRequest{Data: &identityV1.User{}}) // missing role_ids
	assert.Error(t, err)
	_, err = uSvc.Create(ctx, &identityV1.CreateUserRequest{Data: &identityV1.User{RoleId: trans.Ptr(int64(1))}})
	assert.NoError(t, err)
	_, err = uSvc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = uSvc.Update(ctx, &identityV1.UpdateUserRequest{Id: 1, Data: &identityV1.User{RoleId: trans.Ptr(int64(1))}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname"}}})
	assert.NoError(t, err)
	_, _ = uSvc.Delete(ctx, &identityV1.DeleteUserRequest{})
	_, _ = uSvc.UserExists(ctx, &identityV1.UserExistsRequest{})

	// InternalMessageService
	mAuth := &stubMsgAuthCli{valResp: &authenticationV1.ValidateTokenResponse{IsValid: true}}
	imSvc := NewInternalMessageService(bctx, &stubIntMsgCli{}, &stubIntMsgCatCli{}, &stubIntMsgRecCli{}, mAuth, &stubAdminUserCli{}, authenticationV1.ClientType_admin)
	imSvc.RegisterInternalMessagePublisher(&recordingAdminPublisher{})
	imSvc.HandleSubscribe("s1", nil)
	assert.NoError(t, imSvc.HandleAuthorize(nil, "tok"))
	mAuth.valResp = &authenticationV1.ValidateTokenResponse{IsBlocked: true}
	assert.Error(t, imSvc.HandleAuthorize(nil, "tok"))
	mAuth.valResp = &authenticationV1.ValidateTokenResponse{IsValid: false}
	assert.Error(t, imSvc.HandleAuthorize(nil, "tok"))
	mAuth.valErr = errors.New("boom")
	assert.Error(t, imSvc.HandleAuthorize(nil, "tok"))
	_, _ = imSvc.ListMessage(ctx, &paginationV1.PagingRequest{})
	_, _ = imSvc.GetMessage(ctx, &internalMessageV1.GetInternalMessageRequest{})
	_, _ = imSvc.CreateMessage(ctx, &internalMessageV1.CreateInternalMessageRequest{Data: &internalMessageV1.InternalMessage{}})
	_, _ = imSvc.UpdateMessage(ctx, &internalMessageV1.UpdateInternalMessageRequest{Id: 1, Data: &internalMessageV1.InternalMessage{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}}})
	_, _ = imSvc.DeleteMessage(ctx, &internalMessageV1.DeleteInternalMessageRequest{})
	_, _ = imSvc.RevokeMessage(ctx, &internalMessageV1.RevokeMessageRequest{})

	// PermissionService
	pSvc := NewPermissionService(bctx, &stubPermCli{}, nil, &stubAdminRoleCli{}, &stubPermApiCli{}, &stubPermMenuCli{})
	_, err = pSvc.List(unauthCtx, &paginationV1.PagingRequest{})
	assert.Error(t, err)
	_, err = pSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	tenantCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 2, TenantId: trans.Ptr(int64(3))})
	_, err = pSvc.List(tenantCtx, &paginationV1.PagingRequest{})
	assert.NoError(t, err)
	_, _ = pSvc.Get(ctx, &permissionV1.GetPermissionRequest{})
	_, _ = pSvc.Create(ctx, &permissionV1.CreatePermissionRequest{Data: &permissionV1.Permission{}})
	_, _ = pSvc.Update(ctx, &permissionV1.UpdatePermissionRequest{Id: 1, Data: &permissionV1.Permission{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	_, _ = pSvc.Delete(ctx, &permissionV1.DeletePermissionRequest{})

	// Order / PaymentTx / Shipment extra read/delete
	oSvc := &OrderService{orderServiceClient: &stubAdminOrderFullCli{}}
	_, _ = oSvc.List(ctx, &paginationV1.PagingRequest{})
	_, _ = oSvc.Count(ctx, &paginationV1.PagingRequest{})
	_, _ = oSvc.Get(ctx, &orderV1.GetOrderRequest{})
	_, _ = oSvc.Delete(ctx, &orderV1.DeleteOrderRequest{})

	ptSvc := &PaymentTransactionService{paymentTransactionServiceClient: &stubAdminPayTxFullCli{}}
	_, _ = ptSvc.List(ctx, &paginationV1.PagingRequest{})
	_, _ = ptSvc.Count(ctx, &paginationV1.PagingRequest{})
	_, _ = ptSvc.Get(ctx, &paymentV1.GetPaymentTransactionRequest{})
	_, _ = ptSvc.Delete(ctx, &paymentV1.DeletePaymentTransactionRequest{})

	shSvc := &ShipmentService{shipmentServiceClient: &stubAdminShipmentFullCli{}}
	_, _ = shSvc.List(ctx, &paginationV1.PagingRequest{})
	_, _ = shSvc.Count(ctx, &paginationV1.PagingRequest{})
	_, _ = shSvc.Get(ctx, &shippingV1.GetShipmentRequest{})
	_, _ = shSvc.Delete(ctx, &shippingV1.DeleteShipmentRequest{})
}
