package service

import (
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/durationpb"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	"go-wind-shop/app/core/service/internal/data"
)

func TestAuthenticationService_BlockTokenNilAndValidDuration(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	bctx := newTestBootstrapContext()
	tokenCache := data.NewUserTokenCache(bctx, rdb)
	authenticator := data.NewAuthenticator(bctx, newTestAuthOption(), tokenCache)
	svc := &AuthenticationService{
		authenticator: authenticator,
	}

	// Nil Duration must not panic.
	tok1, _, _, err := authenticator.CreateUserToken(t.Context(), authenticationV1.ClientType_admin, &authenticationV1.UserTokenPayload{
		UserId: 101, Username: trans.Ptr("u101"), Jti: trans.Ptr("jti-nil-dur"),
	})
	require.NoError(t, err)
	resp, err := svc.BlockToken(t.Context(), &authenticationV1.BlockTokenRequest{
		UserId:     101,
		ClientType: authenticationV1.ClientType_admin,
		Target:     &authenticationV1.BlockTokenRequest_Token{Token: tok1},
		Duration:   nil,
	})
	require.NoError(t, err)
	require.NotNil(t, resp)

	// Valid Duration must set BlockedUntil to ~now+5m (not multiplied by time.Second twice).
	tok2, _, _, err := authenticator.CreateUserToken(t.Context(), authenticationV1.ClientType_admin, &authenticationV1.UserTokenPayload{
		UserId: 102, Username: trans.Ptr("u102"), Jti: trans.Ptr("jti-5m"),
	})
	require.NoError(t, err)
	before := time.Now()
	resp2, err := svc.BlockToken(t.Context(), &authenticationV1.BlockTokenRequest{
		UserId:     102,
		ClientType: authenticationV1.ClientType_admin,
		Target:     &authenticationV1.BlockTokenRequest_Token{Token: tok2},
		Duration:   durationpb.New(5 * time.Minute),
	})
	require.NoError(t, err)
	require.NotNil(t, resp2.GetBlockedUntil())
	delta := resp2.GetBlockedUntil().AsTime().Sub(before)
	assert.GreaterOrEqual(t, delta, 4*time.Minute)
	assert.LessOrEqual(t, delta, 6*time.Minute)
}
