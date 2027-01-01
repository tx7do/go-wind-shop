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
	cartV1 "go-wind-shop/api/gen/go/cart/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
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

func TestProductAndCartService_CountAndBatchCreate(t *testing.T) {
	env := newTestEntEnv(t)
	bctx := newTestBootstrapContext()

	prodSvc := NewProductService(bctx, data.NewProductRepo(bctx, env.entClient, data.NewProductTranslationRepo(bctx, env.entClient)), nil, nil)
	_, err := prodSvc.BatchCreate(env.ctx, &catalogV1.BatchCreateProductsRequest{
		Items: []*catalogV1.Product{
			{SortOrder: trans.Uint32(1), Translations: []*catalogV1.ProductTranslation{{LanguageCode: trans.String("en"), Name: trans.String("P1")}}},
			{SortOrder: trans.Uint32(2), Translations: []*catalogV1.ProductTranslation{{LanguageCode: trans.String("en"), Name: trans.String("P2")}}},
		},
	})
	require.NoError(t, err)
	pCnt, err := prodSvc.Count(env.ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, int64(2), pCnt.GetCount())

	cartSvc := NewCartService(bctx, data.NewCartRepo(bctx, env.entClient))
	_, err = cartSvc.BatchCreate(env.ctx, &cartV1.BatchCreateCartsRequest{
		Items: []*cartV1.Cart{
			{UserId: trans.Ptr(int64(1))},
			{UserId: trans.Ptr(int64(2))},
		},
	})
	require.NoError(t, err)
	cCnt, err := cartSvc.Count(env.ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, int64(2), cCnt.GetCount())
}
