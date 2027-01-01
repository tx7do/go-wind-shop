package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/go-kratos/kratos/v2/transport"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	authz "github.com/tx7do/kratos-authz/middleware"
	"google.golang.org/grpc"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
)

type stubAuthClient struct {
	authenticationV1.AuthenticationServiceClient
	resp *authenticationV1.ValidateTokenResponse
	err  error
}

func (c *stubAuthClient) ValidateToken(_ context.Context, _ *authenticationV1.ValidateTokenRequest, _ ...grpc.CallOption) (*authenticationV1.ValidateTokenResponse, error) {
	return c.resp, c.err
}

func TestComposedCheckerAndOptions(t *testing.T) {
	// nil funcs fallback to defaults
	cNil := NewAccessTokenCheckerFromFuncs(nil, nil)
	valid, payload := cNil.IsValidAccessToken(context.Background(), "tok", false)
	assert.True(t, valid)
	assert.Nil(t, payload)
	assert.False(t, cNil.IsBlockedAccessToken(context.Background(), "tok"))

	// provided funcs
	expected := &authenticationV1.UserTokenPayload{UserId: 9}
	c := NewAccessTokenCheckerFromFuncs(
		func(_ context.Context, _ string, skip bool) (bool, *authenticationV1.UserTokenPayload) {
			return skip, expected
		},
		func(_ context.Context, tok string) bool {
			return tok == "blocked"
		},
	)
	valid, payload = c.IsValidAccessToken(context.Background(), "tok", true)
	assert.True(t, valid)
	assert.Equal(t, expected, payload)
	assert.True(t, c.IsBlockedAccessToken(context.Background(), "blocked"))
	assert.False(t, c.IsBlockedAccessToken(context.Background(), "ok"))

	// exercise all option helpers
	var o options
	WithAccessTokenCheckerFromFuncs(nil, nil)(&o)
	WithEnableCheckRefreshTokenExpiration(true)(&o)
	WithEnableCheckScopes(true)(&o)
	WithInjectOperatorId(true)(&o)
	WithInjectTenantId(true)(&o)
	WithInjectEnt(false)(&o)
	WithInjectMetadata(false)(&o)
	WithEnableAuthority(true)(&o)
	WithLogger(bLogger.GetLogger())(&o)
	assert.NotNil(t, o.accessTokenChecker)
	assert.True(t, o.enableCheckRefreshTokenExpiration)
	assert.True(t, o.enableCheckScopes)
	assert.True(t, o.injectOperatorId)
	assert.True(t, o.injectTenantId)
	assert.False(t, o.injectEnt)
	assert.False(t, o.injectMetadata)
	assert.True(t, o.enableAuthz)
	assert.NotNil(t, o.log)
}

func TestTokenChecker(t *testing.T) {
	checker := &TokenChecker{
		authenticationServiceClient: &stubAuthClient{err: errors.New("rpc down")},
		clientType:                  authenticationV1.ClientType_admin,
	}
	valid, payload := checker.IsValidAccessToken(context.Background(), "t", false)
	assert.False(t, valid)
	assert.Nil(t, payload)
	assert.True(t, checker.IsBlockedAccessToken(context.Background(), "t"))

	checker.authenticationServiceClient = &stubAuthClient{
		resp: &authenticationV1.ValidateTokenResponse{IsValid: false},
	}
	valid, payload = checker.IsValidAccessToken(context.Background(), "t", true)
	assert.False(t, valid)
	assert.Nil(t, payload)
	assert.True(t, checker.IsBlockedAccessToken(context.Background(), "t"))

	want := &authenticationV1.UserTokenPayload{UserId: 123}
	checker.authenticationServiceClient = &stubAuthClient{
		resp: &authenticationV1.ValidateTokenResponse{IsValid: true, Payload: want},
	}
	valid, payload = checker.IsValidAccessToken(context.Background(), "t", true)
	assert.True(t, valid)
	assert.Equal(t, want, payload)
	assert.False(t, checker.IsBlockedAccessToken(context.Background(), "t"))
}

func TestFromContext_Missing(t *testing.T) {
	got, err := FromContext(context.Background())
	assert.ErrorIs(t, err, ErrMissingJwtToken)
	assert.Nil(t, got)
}

func TestAuthServerMiddleware_InjectAndAuthz(t *testing.T) {
	type reqWithOp struct {
		OperatorId *int64
	}

	tid := int64(5)
	payload := &authenticationV1.UserTokenPayload{
		UserId:   88,
		TenantId: &tid,
		Roles:    []string{"admin"},
	}

	tr := &stubTransporter{op: "/api/test", hdr: stubHeader{"Authorization": "Bearer valid"}}
	ctx := transport.NewServerContext(context.Background(), tr)

	var gotClaims bool
	mw := Server(
		WithAccessTokenChecker(&stubTokenChecker{valid: true, payload: payload}),
		WithInjectOperatorId(true),
		WithInjectTenantId(true),
		WithEnableAuthority(true),
	)
	req := &reqWithOp{}
	_, err := mw(func(ctx context.Context, r any) (any, error) {
		_, ok := authz.FromContext(ctx)
		gotClaims = ok
		return r, nil
	})(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, req.OperatorId)
	assert.Equal(t, int64(88), *req.OperatorId)
	assert.True(t, gotClaims)

	// nil req with injectOperatorId returns ErrInvalidRequest
	_, err = mw(func(ctx context.Context, r any) (any, error) {
		return r, nil
	})(ctx, nil)
	assert.ErrorIs(t, err, ErrInvalidRequest)

	// nil req with injectTenantId only returns ErrInvalidRequest
	mwTenant := Server(
		WithAccessTokenChecker(&stubTokenChecker{valid: true, payload: payload}),
		WithInjectTenantId(true),
		WithEnableAuthority(false),
	)
	_, err = mwTenant(func(ctx context.Context, r any) (any, error) {
		return r, nil
	})(ctx, nil)
	assert.ErrorIs(t, err, ErrInvalidRequest)
}
