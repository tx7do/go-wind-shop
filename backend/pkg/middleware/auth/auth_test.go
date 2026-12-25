package auth

import (
	"context"
	"net/http"
	"testing"

	"github.com/go-kratos/kratos/v2/transport"
	"github.com/stretchr/testify/assert"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
)

type stubHeader map[string]string

func (h stubHeader) Get(key string) string      { return h[key] }
func (h stubHeader) Set(key, value string)      { h[key] = value }
func (h stubHeader) Add(key, value string)      { h[key] = value }
func (h stubHeader) Values(key string) []string { return []string{h[key]} }
func (h stubHeader) Keys() []string {
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	return keys
}

type stubTransporter struct {
	op  string
	hdr stubHeader
}

func (s *stubTransporter) Kind() transport.Kind            { return transport.KindHTTP }
func (s *stubTransporter) Endpoint() string                { return "" }
func (s *stubTransporter) Operation() string               { return s.op }
func (s *stubTransporter) RequestHeader() transport.Header { return s.hdr }
func (s *stubTransporter) ReplyHeader() transport.Header   { return s.hdr }

type stubTokenChecker struct {
	valid   bool
	payload *authenticationV1.UserTokenPayload
}

func (c *stubTokenChecker) IsValidAccessToken(_ context.Context, _ string, _ bool) (bool, *authenticationV1.UserTokenPayload) {
	return c.valid, c.payload
}

func (c *stubTokenChecker) IsBlockedAccessToken(_ context.Context, _ string) bool {
	return false
}

func TestAuthServerMiddleware(t *testing.T) {
	next := func(ctx context.Context, req any) (any, error) {
		op, err := FromContext(ctx)
		if err != nil {
			return nil, err
		}
		return op.GetUserId(), nil
	}

	disableAuthz := func(o *options) { o.enableAuthz = false }

	// Missing transport
	mw := Server(disableAuthz)
	_, err := mw(next)(context.Background(), nil)
	assert.ErrorIs(t, err, ErrWrongContext)

	// Missing bearer token
	trNoTok := &stubTransporter{op: "op", hdr: stubHeader{}}
	ctxNoTok := transport.NewServerContext(context.Background(), trNoTok)
	_, err = mw(next)(ctxNoTok, nil)
	assert.ErrorIs(t, err, ErrMissingBearerToken)

	// Missing access token checker
	tr := &stubTransporter{op: "op", hdr: stubHeader{"Authorization": "Bearer abc"}}
	ctx := transport.NewServerContext(context.Background(), tr)
	_, err = mw(next)(ctx, nil)
	assert.ErrorIs(t, err, ErrAccessTokenCheckerNotConfigured)

	// Invalid/expired token
	mwInvalid := Server(
		disableAuthz,
		WithAccessTokenChecker(&stubTokenChecker{valid: false}),
	)
	_, err = mwInvalid(next)(ctx, nil)
	assert.ErrorIs(t, err, ErrAccessTokenExpired)

	// Valid token passes and injects operator into context
	tid := int64(2)
	mwValid := Server(
		disableAuthz,
		WithAccessTokenChecker(&stubTokenChecker{
			valid:   true,
			payload: &authenticationV1.UserTokenPayload{UserId: 77, TenantId: &tid},
		}),
	)
	res, err := mwValid(next)(ctx, nil)
	assert.NoError(t, err)
	assert.Equal(t, int64(77), res)

	_ = http.MethodGet
}
