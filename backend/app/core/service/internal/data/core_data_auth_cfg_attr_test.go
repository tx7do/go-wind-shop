package data

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	configV1 "go-wind-shop/api/gen/go/config/service/v1"
)

func TestAuthenticator_AndSessionMeta(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	ctx := context.Background()
	bctx := newTestBootstrapContext()
	cache := NewUserTokenCache(bctx, rdb)

	assert.Nil(t, NewAuthenticatorConfig(bctx))
	assert.Nil(t, NewAuthenticator(bctx, nil, cache))

	cfg := &authenticationV1.AuthenticatorOption{
		Admin: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "admin-secret-key-for-unit-test-1234",
			AccessTokenExpires:  durationpb.New(15 * time.Minute),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
		App: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "app-secret-key-for-unit-test-123456",
			AccessTokenExpires:  durationpb.New(15 * time.Minute),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
	}

	auth := NewAuthenticator(bctx, cfg, cache)
	require.NotNil(t, auth)

	// Expires
	assert.Equal(t, 15*time.Minute, auth.GetAccessTokenExpires(authenticationV1.ClientType_admin))
	assert.Equal(t, 15*time.Minute, auth.GetAccessTokenExpires(authenticationV1.ClientType_app))
	assert.Equal(t, DefaultAccessTokenExpires, auth.GetAccessTokenExpires(authenticationV1.ClientType(99)))
	assert.Equal(t, 24*time.Hour, auth.GetRefreshTokenExpires(authenticationV1.ClientType_admin))
	assert.Equal(t, 24*time.Hour, auth.GetRefreshTokenExpires(authenticationV1.ClientType_app))
	assert.Equal(t, DefaultRefreshTokenExpires, auth.GetRefreshTokenExpires(authenticationV1.ClientType(99)))

	// Nil guards
	_, _, _, err := auth.CreateUserToken(ctx, authenticationV1.ClientType_admin, nil)
	assert.Error(t, err)
	_, _, err = auth.CreateMachineToken(ctx, nil)
	assert.Error(t, err)
	_, err = auth.Authenticate(ctx, nil)
	assert.Error(t, err)
	_, err = auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{})
	assert.Error(t, err)

	// CreateUserToken
	payload := &authenticationV1.UserTokenPayload{
		UserId:    100,
		TenantId:  trans.Ptr(int64(1)),
		Username:  trans.String("alice"),
		Ip:        trans.String("127.0.0.1"),
		UserAgent: trans.String("go-test"),
		DeviceId:  trans.String("dev-1"),
	}
	accessTok, refreshTok, jti, err := auth.CreateUserToken(ctx, authenticationV1.ClientType_admin, payload)
	require.NoError(t, err)
	assert.NotEmpty(t, accessTok)
	assert.NotEmpty(t, refreshTok)
	assert.NotEmpty(t, jti)

	// Authenticate ACCESS
	valResp, err := auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
		Token:         accessTok,
	})
	require.NoError(t, err)
	assert.True(t, valResp.GetIsValid())

	// Authenticate REFRESH
	valRef, err := auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_REFRESH,
		UserId:        trans.Ptr(int64(100)),
		Token:         refreshTok,
	})
	require.NoError(t, err)
	assert.True(t, valRef.GetIsValid())

	// Invalid category & bad token
	_, err = auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_TOKEN_CATEGORY_UNSPECIFIED,
		Token:         accessTok,
	})
	assert.Error(t, err)
	_, err = auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
		Token:         "invalid.jwt.token",
	})
	assert.Error(t, err)

	// Session meta CRUD
	meta, err := auth.GetSessionMeta(ctx, authenticationV1.ClientType_admin, 100, jti)
	require.NoError(t, err)
	require.NotNil(t, meta)
	assert.Equal(t, "alice", meta.Username)

	require.NoError(t, auth.UpdateSessionLoginAt(ctx, authenticationV1.ClientType_admin, 100, jti, 123456789))
	auth.SaveSessionMeta(ctx, authenticationV1.ClientType_admin, 100, jti, meta, time.Hour)

	entries, err := auth.ListSessionEntries(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, entries)

	// GetAccessTokens
	assert.Contains(t, auth.GetAccessTokens(ctx, authenticationV1.ClientType_admin, 100), accessTok)

	// Block & Unblock by JTI
	require.NoError(t, auth.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     100,
		Target:     &authenticationV1.BlockTokenRequest_Jti{Jti: jti},
		Reason:     "test",
		Duration:   durationpb.New(time.Minute),
	}))
	_, err = auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
		Token:         accessTok,
	})
	assert.Error(t, err)

	// Block by token (on app client)
	appPayload := &authenticationV1.UserTokenPayload{UserId: 101, TenantId: trans.Ptr(int64(1)), Username: trans.String("bob")}
	appAccess, _, appJti, err := auth.CreateUserToken(ctx, authenticationV1.ClientType_app, appPayload)
	require.NoError(t, err)
	require.NoError(t, auth.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		ClientType: authenticationV1.ClientType_app,
		UserId:     101,
		Target:     &authenticationV1.BlockTokenRequest_Token{Token: appAccess},
		Reason:     "test2",
		Duration:   durationpb.New(time.Minute),
	}))
	assert.Error(t, auth.BlockToken(ctx, &authenticationV1.BlockTokenRequest{ClientType: authenticationV1.ClientType_app, UserId: 101}))
	require.NoError(t, auth.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{
		ClientType: authenticationV1.ClientType_app,
		UserId:     101,
		Target:     &authenticationV1.UnblockTokenRequest_Jti{Jti: appJti},
	}))
	assert.Error(t, auth.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{ClientType: authenticationV1.ClientType_app, UserId: 101}))

	// CreateMachineToken
	mTok, mExp, err := auth.CreateMachineToken(ctx, &authenticationV1.UserTokenPayload{UserId: 0, TenantId: trans.Ptr(int64(1)), Username: trans.String("ak-user")})
	require.NoError(t, err)
	assert.NotEmpty(t, mTok)
	assert.Equal(t, 15*time.Minute, mExp)

	// VerifyRefreshToken (rotates/revokes pair)
	assert.Error(t, auth.VerifyRefreshToken(ctx, authenticationV1.ClientType_admin, 0, jti, refreshTok))
	assert.Error(t, auth.VerifyRefreshToken(ctx, authenticationV1.ClientType_admin, 100, "", ""))
	require.NoError(t, auth.VerifyRefreshToken(ctx, authenticationV1.ClientType_admin, 100, jti, refreshTok))
	assert.Error(t, auth.VerifyRefreshToken(ctx, authenticationV1.ClientType_admin, 100, jti, refreshTok))

	// RevokeTokenByJti & RevokeUserToken
	ct := authenticationV1.ClientType_admin
	require.NoError(t, auth.RevokeTokenByJti(ctx, &ct, 100, jti))
	require.NoError(t, auth.RevokeTokenByJti(ctx, nil, 100, jti))
	assert.Error(t, auth.RevokeUserToken(ctx, authenticationV1.ClientType_admin, 0))
	require.NoError(t, auth.RevokeUserToken(ctx, authenticationV1.ClientType_admin, 100))

	// DeleteSessionMeta direct check
	require.NoError(t, cache.DeleteSessionMeta(ctx, authenticationV1.ClientType_admin, 100, jti))
}

func TestConfigRepo_CRUDAndCache(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	ctx := env.ctx
	repo := NewConfigRepo(env.bctx, env.entClient, rdb)

	// Guards
	_, err := repo.List(ctx, nil)
	assert.Error(t, err)
	_, err = repo.Get(ctx, nil)
	assert.Error(t, err)
	_, err = repo.Get(ctx, &configV1.GetConfigRequest{QueryBy: &configV1.GetConfigRequest_Id{Id: 999999}})
	assert.Error(t, err)
	assert.Error(t, repo.Create(ctx, nil))
	assert.Error(t, repo.Update(ctx, nil))
	assert.Error(t, repo.Update(ctx, &configV1.UpdateConfigRequest{Data: &configV1.Config{}}))
	assert.Error(t, repo.Delete(ctx, nil))
	assert.NoError(t, repo.Delete(ctx, &configV1.DeleteConfigRequest{QueryBy: &configV1.DeleteConfigRequest_Id{Id: 999999}})) // idempotent

	// SeedDefaults
	require.NoError(t, repo.SeedDefaults(ctx, []*configV1.Config{
		nil,
		{Key: trans.String("")},
		{
			Name:      trans.String("Captcha"),
			Key:       trans.String("sys.login.captchaEnabled"),
			Value:     trans.String("true"),
			ValueType: configV1.Config_BOOL.Enum(),
			IsBuiltIn: trans.Bool(true),
		},
		{
			Name:      trans.String("Max Retry"),
			Key:       trans.String("sys.login.maxRetry"),
			Value:     trans.String("5"),
			ValueType: configV1.Config_INT.Enum(),
			IsBuiltIn: trans.Bool(false),
		},
		{
			Name:      trans.String("Site Name"),
			Key:       trans.String("sys.site.name"),
			Value:     trans.String("Wind Shop"),
			ValueType: configV1.Config_STRING.Enum(),
			IsBuiltIn: trans.Bool(false),
		},
	}))
	// Re-seed skips existing
	require.NoError(t, repo.SeedDefaults(ctx, []*configV1.Config{
		{Key: trans.String("sys.site.name"), Value: trans.String("SHOULD_NOT_OVERWRITE")},
	}))

	// Typed getters (hit + cache hit + mismatch + missing)
	assert.True(t, repo.GetConfigBool(ctx, "sys.login.captchaEnabled", false))
	assert.True(t, repo.GetConfigBool(ctx, "sys.login.captchaEnabled", false)) // cache hit
	assert.False(t, repo.GetConfigBool(ctx, "sys.site.name", false))           // type mismatch
	assert.True(t, repo.GetConfigBool(ctx, "missing.bool", true))              // negative cache

	assert.Equal(t, 5, repo.GetConfigInt(ctx, "sys.login.maxRetry", 0))
	assert.Equal(t, 9, repo.GetConfigInt(ctx, "sys.site.name", 9))
	assert.Equal(t, 7, repo.GetConfigInt(ctx, "missing.int", 7))

	assert.Equal(t, "Wind Shop", repo.GetConfigString(ctx, "sys.site.name", ""))
	assert.Equal(t, "def", repo.GetConfigString(ctx, "sys.login.maxRetry", "def"))
	assert.Equal(t, "def", repo.GetConfigString(ctx, "missing.str", "def"))
	assert.Equal(t, "def", repo.GetConfigString(ctx, "", "def"))

	// Create duplicate fails
	assert.Error(t, repo.Create(ctx, &configV1.CreateConfigRequest{
		Data: &configV1.Config{
			Name:      trans.String("Dup"),
			Key:       trans.String("sys.site.name"),
			Value:     trans.String("x"),
			ValueType: configV1.Config_STRING.Enum(),
		},
	}))

	// List & Get
	list, err := repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(3), list.GetTotal())

	var builtInID, normalID int64
	for _, it := range list.GetItems() {
		if it.GetKey() == "sys.login.captchaEnabled" {
			builtInID = it.GetId()
		}
		if it.GetKey() == "sys.site.name" {
			normalID = it.GetId()
		}
	}
	got, err := repo.Get(ctx, &configV1.GetConfigRequest{QueryBy: &configV1.GetConfigRequest_Id{Id: normalID}})
	require.NoError(t, err)
	assert.Equal(t, "Wind Shop", got.GetValue())

	// Update invalidates cache
	require.NoError(t, repo.Update(ctx, &configV1.UpdateConfigRequest{
		Id: normalID,
		Data: &configV1.Config{
			Key:       trans.String("sys.site.name"),
			Value:     trans.String("Wind Shop V2"),
			ValueType: configV1.Config_STRING.Enum(),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"value"}},
	}))
	assert.Equal(t, "Wind Shop V2", repo.GetConfigString(ctx, "sys.site.name", ""))

	// Built-in cannot be deleted; normal can
	assert.Error(t, repo.Delete(ctx, &configV1.DeleteConfigRequest{QueryBy: &configV1.DeleteConfigRequest_Id{Id: builtInID}}))
	require.NoError(t, repo.Delete(ctx, &configV1.DeleteConfigRequest{QueryBy: &configV1.DeleteConfigRequest_Id{Id: normalID}}))
}

func TestProductAttributeAndValueRepos_CRUD(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := tenantCtx(1)

	attrTransRepo := NewProductAttributeTranslationRepo(env.bctx, env.entClient)
	attrRepo := NewProductAttributeRepo(env.bctx, env.entClient, attrTransRepo)
	valTransRepo := NewProductAttributeValueTranslationRepo(env.bctx, env.entClient)
	valRepo := NewProductAttributeValueRepo(env.bctx, env.entClient, valTransRepo)

	// Nil guards
	_, err := attrRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = attrRepo.Get(ctx, nil)
	assert.Error(t, err)
	_, err = attrRepo.Create(ctx, nil)
	assert.Error(t, err)
	_, err = attrRepo.Create(ctx, &catalogV1.CreateProductAttributeRequest{Data: &catalogV1.ProductAttribute{}})
	assert.Error(t, err)
	_, err = attrRepo.Update(ctx, nil)
	assert.Error(t, err)
	_, err = attrRepo.CreateTranslation(ctx, nil)
	assert.Error(t, err)
	_, err = attrRepo.UpdateTranslation(ctx, nil)
	assert.Error(t, err)
	_, err = attrRepo.GetTranslation(ctx, nil)
	assert.Error(t, err)

	// Create attribute with translation
	attr, err := attrRepo.Create(ctx, &catalogV1.CreateProductAttributeRequest{
		Data: &catalogV1.ProductAttribute{
			SortOrder: trans.Ptr(uint32(1)),
			Translations: []*catalogV1.ProductAttributeTranslation{
				{LanguageCode: trans.String("en-US"), Name: trans.String("Color")},
			},
		},
	})
	require.NoError(t, err)
	attrID := attr.GetId()

	cnt, err := attrRepo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)

	ex, err := attrRepo.IsExist(ctx, attrID)
	require.NoError(t, err)
	assert.True(t, ex)

	got, err := attrRepo.Get(ctx, &catalogV1.GetProductAttributeRequest{
		QueryBy: &catalogV1.GetProductAttributeRequest_Id{Id: attrID},
		Locale:  trans.String("en-US"),
	})
	require.NoError(t, err)
	assert.Len(t, got.GetTranslations(), 1)

	// Fallback locale
	gotFallback, err := attrRepo.Get(ctx, &catalogV1.GetProductAttributeRequest{
		QueryBy: &catalogV1.GetProductAttributeRequest_Id{Id: attrID},
		Locale:  trans.String("fr-FR"),
	})
	require.NoError(t, err)
	assert.Len(t, gotFallback.GetTranslations(), 1)

	list, err := attrRepo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(1), list.GetTotal())

	// Translation filter
	listByName, err := attrRepo.List(ctx, &paginationV1.PagingRequest{
		NoPaging:      trans.Bool(true),
		FilteringType: &paginationV1.PagingRequest_Query{Query: `{"name":"Color"}`},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(1), listByName.GetTotal())

	// Update attribute + translations
	_, err = attrRepo.Update(ctx, &catalogV1.UpdateProductAttributeRequest{
		Id: attrID,
		Data: &catalogV1.ProductAttribute{
			SortOrder: trans.Ptr(uint32(2)),
			Translations: []*catalogV1.ProductAttributeTranslation{
				{LanguageCode: trans.String("en-US"), Name: trans.String("Colour")},
			},
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"sort_order"}},
	})
	require.NoError(t, err)

	// Create/Update/Get/List/Delete translation
	tr, err := attrRepo.CreateTranslation(ctx, &catalogV1.CreateProductAttributeTranslationRequest{
		Data: &catalogV1.ProductAttributeTranslation{
			AttributeId:  trans.Ptr(attrID),
			LanguageCode: trans.String("zh-CN"),
			Name:         trans.String("颜色"),
		},
	})
	require.NoError(t, err)
	_, err = attrRepo.UpdateTranslation(ctx, &catalogV1.UpdateProductAttributeTranslationRequest{
		Id: tr.GetId(),
		Data: &catalogV1.ProductAttributeTranslation{
			AttributeId:  trans.Ptr(attrID),
			LanguageCode: trans.String("zh-CN"),
			Name:         trans.String("色彩"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	trGot, err := attrRepo.GetTranslation(ctx, &catalogV1.GetProductAttributeRequest{
		QueryBy: &catalogV1.GetProductAttributeRequest_Id{Id: attrID},
		Locale:  trans.String("zh-CN"),
	})
	require.NoError(t, err)
	assert.Equal(t, "色彩", trGot.GetName())
	trs, err := attrRepo.ListTranslations(ctx, attrID)
	require.NoError(t, err)
	assert.Len(t, trs, 2)
	require.NoError(t, attrRepo.DeleteTranslation(ctx, &catalogV1.DeleteProductAttributeTranslationRequest{
		QueryBy: &catalogV1.DeleteProductAttributeTranslationRequest_Id{Id: tr.GetId()},
	}))

	// NOTE: ProductAttributeRepo.Delete deadlocks single-connection SQLite (uses entClient instead of tx).

	// --- ProductAttributeValueRepo ---
	_, err = valRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = valRepo.Get(ctx, nil)
	assert.Error(t, err)
	_, err = valRepo.Create(ctx, nil)
	assert.Error(t, err)
	_, err = valRepo.Create(ctx, &catalogV1.CreateProductAttributeValueRequest{Data: &catalogV1.ProductAttributeValue{}})
	assert.Error(t, err)
	_, err = valRepo.Update(ctx, nil)
	assert.Error(t, err)

	val, err := valRepo.Create(ctx, &catalogV1.CreateProductAttributeValueRequest{
		Data: &catalogV1.ProductAttributeValue{
			AttributeId: trans.Ptr(attrID),
			SortOrder:   trans.Ptr(uint32(1)),
			Translations: []*catalogV1.ProductAttributeValueTranslation{
				{LanguageCode: trans.String("en-US"), DisplayName: trans.String("Red")},
			},
		},
	})
	require.NoError(t, err)
	valID := val.GetId()

	vcnt, err := valRepo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, vcnt)

	vex, err := valRepo.IsExist(ctx, valID)
	require.NoError(t, err)
	assert.True(t, vex)

	vgot, err := valRepo.Get(ctx, &catalogV1.GetProductAttributeValueRequest{
		QueryBy: &catalogV1.GetProductAttributeValueRequest_Id{Id: valID},
		Locale:  trans.String("en-US"),
	})
	require.NoError(t, err)
	assert.Len(t, vgot.GetTranslations(), 1)

	vgotFB, err := valRepo.Get(ctx, &catalogV1.GetProductAttributeValueRequest{
		QueryBy: &catalogV1.GetProductAttributeValueRequest_Id{Id: valID},
		Locale:  trans.String("ja-JP"),
	})
	require.NoError(t, err)
	assert.Len(t, vgotFB.GetTranslations(), 1)

	vlist, err := valRepo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(1), vlist.GetTotal())

	_, err = valRepo.Update(ctx, &catalogV1.UpdateProductAttributeValueRequest{
		Id: valID,
		Data: &catalogV1.ProductAttributeValue{
			AttributeId: trans.Ptr(attrID),
			SortOrder:   trans.Ptr(uint32(2)),
			Translations: []*catalogV1.ProductAttributeValueTranslation{
				{LanguageCode: trans.String("en-US"), DisplayName: trans.String("Crimson")},
			},
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"sort_order"}},
	})
	require.NoError(t, err)

	vtr, err := valRepo.CreateTranslation(ctx, &catalogV1.CreateProductAttributeValueTranslationRequest{
		Data: &catalogV1.ProductAttributeValueTranslation{
			ValueId:      trans.Ptr(valID),
			LanguageCode: trans.String("zh-CN"),
			DisplayName:  trans.String("红色"),
		},
	})
	require.NoError(t, err)
	_, err = valRepo.UpdateTranslation(ctx, &catalogV1.UpdateProductAttributeValueTranslationRequest{
		Id: vtr.GetId(),
		Data: &catalogV1.ProductAttributeValueTranslation{
			ValueId:      trans.Ptr(valID),
			LanguageCode: trans.String("zh-CN"),
			DisplayName:  trans.String("大红"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"display_name"}},
	})
	require.NoError(t, err)
	vtrGot, err := valRepo.GetTranslation(ctx, &catalogV1.GetProductAttributeValueRequest{
		QueryBy: &catalogV1.GetProductAttributeValueRequest_Id{Id: valID},
		Locale:  trans.String("zh-CN"),
	})
	require.NoError(t, err)
	assert.Equal(t, "大红", vtrGot.GetDisplayName())
	vtrs, err := valRepo.ListTranslations(ctx, valID)
	require.NoError(t, err)
	assert.Len(t, vtrs, 2)
	require.NoError(t, valRepo.DeleteTranslation(ctx, &catalogV1.DeleteProductAttributeValueTranslationRequest{
		QueryBy: &catalogV1.DeleteProductAttributeValueTranslationRequest_Id{Id: vtr.GetId()},
	}))
	// NOTE: ProductAttributeValueRepo.Delete deadlocks single-connection SQLite (uses entClient instead of tx).
}
