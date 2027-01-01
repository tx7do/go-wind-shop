package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	aiV1 "go-wind-shop/api/gen/go/ai/service/v1"
	auditV1 "go-wind-shop/api/gen/go/audit/service/v1"
	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	couponV1 "go-wind-shop/api/gen/go/coupon/service/v1"
	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
	"go-wind-shop/pkg/middleware/auth"
)

// --- AuditExportService ---

type stubExpLoginCli struct{ auditV1.LoginAuditLogServiceClient }

func (c *stubExpLoginCli) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*auditV1.ListLoginAuditLogResponse, error) {
	return &auditV1.ListLoginAuditLogResponse{
		Items: []*auditV1.LoginAuditLog{{Username: trans.Ptr("u1")}},
		Total: 1,
	}, nil
}

type stubExpApiCli struct{ auditV1.ApiAuditLogServiceClient }

func (c *stubExpApiCli) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*auditV1.ListApiAuditLogResponse, error) {
	return &auditV1.ListApiAuditLogResponse{
		Items: []*auditV1.ApiAuditLog{{Path: trans.Ptr("/a")}},
		Total: 1,
	}, nil
}

type stubExpOpCli struct{ auditV1.OperationAuditLogServiceClient }

func (c *stubExpOpCli) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*auditV1.ListOperationAuditLogResponse, error) {
	return &auditV1.ListOperationAuditLogResponse{
		Items: []*auditV1.OperationAuditLog{{ResourceType: trans.Ptr("order")}},
		Total: 1,
	}, nil
}

type stubExpDataCli struct{ auditV1.DataAccessAuditLogServiceClient }

func (c *stubExpDataCli) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*auditV1.ListDataAccessAuditLogResponse, error) {
	return &auditV1.ListDataAccessAuditLogResponse{
		Items: []*auditV1.DataAccessAuditLog{{TableName: trans.Ptr("users")}},
		Total: 1,
	}, nil
}

type stubExpPermCli struct{ auditV1.PermissionAuditLogServiceClient }

func (c *stubExpPermCli) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*auditV1.ListPermissionAuditLogResponse, error) {
	return &auditV1.ListPermissionAuditLogResponse{
		Items: []*auditV1.PermissionAuditLog{{Reason: trans.Ptr("r")}},
		Total: 1,
	}, nil
}

type stubExpPolicyCli struct{ permissionV1.PolicyEvaluationLogServiceClient }

func (c *stubExpPolicyCli) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListPolicyEvaluationLogResponse, error) {
	return &permissionV1.ListPolicyEvaluationLogResponse{
		Items: []*permissionV1.PolicyEvaluationLog{{UserId: trans.Ptr(int64(1))}},
		Total: 1,
	}, nil
}

type stubExpUsageCli struct{ aiV1.AiUsageLogServiceClient }

func (c *stubExpUsageCli) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*aiV1.ListAiUsageLogResponse, error) {
	return &aiV1.ListAiUsageLogResponse{
		Items: []*aiV1.AiUsageLog{{}},
		Total: 1,
	}, nil
}

type stubExpOrderCli struct{ orderV1.OrderServiceClient }

func (c *stubExpOrderCli) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*orderV1.ListOrderResponse, error) {
	return &orderV1.ListOrderResponse{
		Items: []*orderV1.Order{{}},
		Total: 1,
	}, nil
}

func TestAdminAuditExportService_Coverage(t *testing.T) {
	bctx, _, _ := newGenAdminCtx()
	checker := &stubTokenChecker{
		valid:   true,
		payload: &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(0)), IsPlatformAdmin: trans.Ptr(true)},
	}
	svc := NewAuditExportService(
		bctx,
		&stubExpLoginCli{},
		&stubExpApiCli{},
		&stubExpOpCli{},
		&stubExpDataCli{},
		&stubExpPermCli{},
		&stubExpPolicyCli{},
		&stubExpUsageCli{},
		&stubExpOrderCli{},
		checker,
	)

	// Missing auth -> 401
	rec := httptest.NewRecorder()
	_ = svc.ServeExport(rec, httptest.NewRequest(http.MethodGet, "/export?type=login", nil))
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	// Invalid type -> 400
	req := httptest.NewRequest(http.MethodGet, "/export?type=unknown", nil)
	req.Header.Set("Authorization", "Bearer tok")
	rec = httptest.NewRecorder()
	_ = svc.ServeExport(rec, req)
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	// All audit types in CSV and one in XLSX
	for _, typ := range []string{"login", "api", "operation", "data_access", "permission", "policy_evaluation"} {
		for _, fmt := range []string{"csv", "xlsx"} {
			r := httptest.NewRequest(http.MethodGet, "/export?type="+typ+"&format="+fmt+"&maxRows=10", nil)
			r.Header.Set("Authorization", "Bearer tok")
			w := httptest.NewRecorder()
			_ = svc.ServeExport(w, r)
			assert.Equal(t, http.StatusOK, w.Code, "type=%s fmt=%s", typ, fmt)
		}
	}

	// AI usage export
	for _, fmt := range []string{"csv", "xlsx"} {
		r := httptest.NewRequest(http.MethodGet, "/ai-export?format="+fmt, nil)
		r.Header.Set("Authorization", "Bearer tok")
		w := httptest.NewRecorder()
		_ = svc.ServeAiUsageExport(w, r)
		assert.Equal(t, http.StatusOK, w.Code)
	}

	// Orders export
	for _, fmt := range []string{"csv", "xlsx"} {
		r := httptest.NewRequest(http.MethodGet, "/orders-export?format="+fmt, nil)
		r.Header.Set("Authorization", "Bearer tok")
		w := httptest.NewRecorder()
		_ = svc.ServeOrdersExport(w, r)
		assert.Equal(t, http.StatusOK, w.Code)
	}
}

// --- AuthenticationService ---

type stubAdminAuthServiceClient struct {
	authenticationV1.AuthenticationServiceClient
	lastLogin  *authenticationV1.LoginRequest
	lastLogout *authenticationV1.LogoutRequest
}

func (c *stubAdminAuthServiceClient) Login(_ context.Context, req *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	c.lastLogin = req
	return &authenticationV1.LoginResponse{}, nil
}
func (c *stubAdminAuthServiceClient) Logout(_ context.Context, req *authenticationV1.LogoutRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastLogout = req
	return &emptypb.Empty{}, nil
}
func (c *stubAdminAuthServiceClient) RefreshToken(_ context.Context, req *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	return &authenticationV1.LoginResponse{}, nil
}

func TestAdminAuthenticationService_Coverage(t *testing.T) {
	bctx, _, unauthCtx := newGenAdminCtx()
	cli := &stubAdminAuthServiceClient{}
	svc := NewAuthenticationService(bctx, cli, nil, nil)
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   7,
		Username: trans.Ptr("root"),
		Jti:      trans.Ptr("jti-1"),
	})

	_, err := svc.Login(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Login(ctx, &authenticationV1.LoginRequest{})
	require.NoError(t, err)
	assert.Equal(t, authenticationV1.ClientType_admin, cli.lastLogin.GetClientType())

	_, err = svc.Login(unauthCtx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType_refresh_token})
	assert.Error(t, err)
	_, err = svc.Login(ctx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType_refresh_token})
	require.NoError(t, err)
	assert.Equal(t, int64(7), cli.lastLogin.GetUserId())

	_, err = svc.Logout(unauthCtx, &emptypb.Empty{})
	assert.Error(t, err)
	_, err = svc.Logout(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, int64(7), cli.lastLogout.GetUserId())

	_, err = svc.RefreshToken(ctx, nil)
	assert.Error(t, err)
	_, err = svc.RefreshToken(ctx, &authenticationV1.LoginRequest{})
	assert.Error(t, err)
	_, err = svc.RefreshToken(ctx, &authenticationV1.LoginRequest{
		UserId:       trans.Ptr(int64(7)),
		Jti:          trans.Ptr("jti-1"),
		RefreshToken: trans.Ptr("rt-1"),
	})
	assert.NoError(t, err)

	_, err = svc.WhoAmI(unauthCtx, &emptypb.Empty{})
	assert.Error(t, err)
	who, err := svc.WhoAmI(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, "root", who.GetUsername())
}

// --- CouponTemplateService & UserCouponService ---

type stubCouponTemplateClient struct{ couponV1.CouponTemplateServiceClient }

func (c *stubCouponTemplateClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*couponV1.ListCouponTemplateResponse, error) {
	return &couponV1.ListCouponTemplateResponse{}, nil
}
func (c *stubCouponTemplateClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*couponV1.CountCouponTemplateResponse, error) {
	return &couponV1.CountCouponTemplateResponse{}, nil
}
func (c *stubCouponTemplateClient) Get(context.Context, *couponV1.GetCouponTemplateRequest, ...grpc.CallOption) (*couponV1.CouponTemplate, error) {
	return &couponV1.CouponTemplate{}, nil
}
func (c *stubCouponTemplateClient) Create(context.Context, *couponV1.CreateCouponTemplateRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *stubCouponTemplateClient) Update(context.Context, *couponV1.UpdateCouponTemplateRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *stubCouponTemplateClient) Delete(context.Context, *couponV1.DeleteCouponTemplateRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubAdminUserCouponClient struct{ couponV1.UserCouponServiceClient }

func (c *stubAdminUserCouponClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*couponV1.ListUserCouponResponse, error) {
	return &couponV1.ListUserCouponResponse{}, nil
}
func (c *stubAdminUserCouponClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*couponV1.CountUserCouponResponse, error) {
	return &couponV1.CountUserCouponResponse{}, nil
}
func (c *stubAdminUserCouponClient) Get(context.Context, *couponV1.GetUserCouponRequest, ...grpc.CallOption) (*couponV1.UserCoupon, error) {
	return &couponV1.UserCoupon{}, nil
}
func (c *stubAdminUserCouponClient) Create(context.Context, *couponV1.CreateUserCouponRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *stubAdminUserCouponClient) Delete(context.Context, *couponV1.DeleteUserCouponRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestAdminCouponServices_Coverage(t *testing.T) {
	bctx, ctx, unauthCtx := newGenAdminCtx()
	ctSvc := NewCouponTemplateService(bctx, &stubCouponTemplateClient{})
	_, _ = ctSvc.List(ctx, &paginationV1.PagingRequest{})
	_, _ = ctSvc.Count(ctx, &paginationV1.PagingRequest{})
	_, _ = ctSvc.Get(ctx, &couponV1.GetCouponTemplateRequest{})
	_, err := ctSvc.Create(ctx, &couponV1.CreateCouponTemplateRequest{})
	assert.Error(t, err)
	_, err = ctSvc.Create(unauthCtx, &couponV1.CreateCouponTemplateRequest{Data: &couponV1.CouponTemplate{}})
	assert.Error(t, err)
	_, err = ctSvc.Create(ctx, &couponV1.CreateCouponTemplateRequest{Data: &couponV1.CouponTemplate{}})
	assert.NoError(t, err)
	_, err = ctSvc.Update(ctx, &couponV1.UpdateCouponTemplateRequest{})
	assert.Error(t, err)
	_, err = ctSvc.Update(unauthCtx, &couponV1.UpdateCouponTemplateRequest{Data: &couponV1.CouponTemplate{}})
	assert.Error(t, err)
	_, err = ctSvc.Update(ctx, &couponV1.UpdateCouponTemplateRequest{Id: 1, Data: &couponV1.CouponTemplate{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	assert.NoError(t, err)
	_, _ = ctSvc.Delete(ctx, &couponV1.DeleteCouponTemplateRequest{})

	ucSvc := NewUserCouponService(bctx, &stubAdminUserCouponClient{})
	_, _ = ucSvc.List(ctx, &paginationV1.PagingRequest{})
	_, _ = ucSvc.Count(ctx, &paginationV1.PagingRequest{})
	_, _ = ucSvc.Get(ctx, &couponV1.GetUserCouponRequest{})
	_, err = ucSvc.Create(ctx, &couponV1.CreateUserCouponRequest{})
	assert.Error(t, err)
	_, err = ucSvc.Create(unauthCtx, &couponV1.CreateUserCouponRequest{Data: &couponV1.UserCoupon{}})
	assert.Error(t, err)
	_, err = ucSvc.Create(ctx, &couponV1.CreateUserCouponRequest{Data: &couponV1.UserCoupon{}})
	assert.NoError(t, err)
	_, _ = ucSvc.Delete(ctx, &couponV1.DeleteUserCouponRequest{})
}
