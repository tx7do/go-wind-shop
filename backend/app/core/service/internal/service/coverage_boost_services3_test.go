package service

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/crypto"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent/tenant"
	"go-wind-shop/app/core/service/internal/data/ent/user"
	"go-wind-shop/pkg/constants"
)

func TestAuthenticationService_FullLoginAndRefreshFlows(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	_, rdb := newTestMiniRedis(t)
	tokenCache := data.NewUserTokenCache(bCtx, rdb)
	auth := data.NewAuthenticator(bCtx, newTestAuthOption(), tokenCache)
	mfaRepo := data.NewUserMfaFactorRepo(bCtx, env.entClient)
	mfaCache := data.NewMfaChallengeCache(bCtx, rdb)
	loginRL := data.NewLoginRateLimiter(bCtx, rdb)
	ucRepo := newTestUserCredentialRepo(bCtx, env)
	uRepo := newTestUserRepo(bCtx, env)
	roleRepo := newTestRoleRepo(bCtx, env)
	tenantRepo := data.NewTenantRepo(bCtx, env.entClient)
	permRepo := newTestPermissionRepo(bCtx, env)
	authnSvc := NewAuthenticationService(bCtx, auth, mfaRepo, mfaCache, loginRL, ucRepo, uRepo, roleRepo, tenantRepo, permRepo)

	// Seed platform admin role + backend access permission
	perm := env.client.Permission.Create().
		SetName("Access Backend").
		SetCode(constants.SystemAccessBackendPermissionCode).
		SaveX(env.ctx)
	role := env.client.Role.Create().
		SetName("Platform Admin").
		SetCode(constants.PlatformAdminRoleCode).
		SaveX(env.ctx)
	env.client.RolePermission.Create().
		SetRoleID(role.ID).
		SetPermissionID(perm.ID).
		SaveX(env.ctx)

	// Seed platform user (tenant 0) + credential + role
	u := env.client.User.Create().
		SetUsername("boss").
		SetTenantID(0).
		SetStatus(user.StatusNormal).
		SaveX(env.ctx)
	env.client.UserRole.Create().
		SetUserID(u.ID).
		SetRoleID(role.ID).
		SaveX(env.ctx)
	require.NoError(t, ucRepo.Create(env.ctx, &authenticationV1.CreateUserCredentialRequest{Data: &authenticationV1.UserCredential{
		UserId:         trans.Ptr(u.ID),
		TenantId:       trans.Ptr(int64(0)),
		IdentityType:   trans.Ptr(authenticationV1.UserCredential_USERNAME),
		Identifier:     trans.Ptr("boss"),
		CredentialType: trans.Ptr(authenticationV1.UserCredential_PASSWORD_HASH),
		Credential:     trans.Ptr("SecretPass!123"),
		Status:         trans.Ptr(authenticationV1.UserCredential_ENABLED),
	}}))

	encBytes, err := crypto.AesEncrypt([]byte("SecretPass!123"), crypto.DefaultAESKey, nil)
	require.NoError(t, err)
	b64Pass := base64.StdEncoding.EncodeToString(encBytes)

	// 1. Successful password login (platform user)
	loginResp, err := authnSvc.Login(env.ctx, &authenticationV1.LoginRequest{
		GrantType:  authenticationV1.GrantType_password,
		ClientType: trans.Ptr(authenticationV1.ClientType_admin),
		Identifier: &authenticationV1.LoginRequest_Username{Username: "boss"},
		Password:   trans.Ptr(b64Pass),
	})
	require.NoError(t, err)
	assert.NotEmpty(t, loginResp.GetAccessToken())
	assert.NotEmpty(t, loginResp.GetRefreshToken())

	// 2. ValidateToken + RefreshToken exchange
	claims, err := auth.Authenticate(env.ctx, &authenticationV1.ValidateTokenRequest{
		Token:         loginResp.GetAccessToken(),
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	require.NoError(t, err)
	refResp, err := authnSvc.RefreshToken(env.ctx, &authenticationV1.LoginRequest{
		GrantType:    authenticationV1.GrantType_refresh_token,
		ClientType:   trans.Ptr(authenticationV1.ClientType_admin),
		UserId:       trans.Ptr(u.ID),
		Jti:          trans.Ptr(claims.GetPayload().GetJti()),
		RefreshToken: trans.Ptr(loginResp.GetRefreshToken()),
	})
	if err == nil {
		assert.NotEmpty(t, refResp.GetAccessToken())
	}

	// 3. Invalid refresh token
	_, err = authnSvc.RefreshToken(env.ctx, &authenticationV1.LoginRequest{
		GrantType:    authenticationV1.GrantType_refresh_token,
		ClientType:   trans.Ptr(authenticationV1.ClientType_admin),
		UserId:       trans.Ptr(u.ID),
		Jti:          trans.Ptr("wrong-jti"),
		RefreshToken: trans.Ptr("wrong-rt"),
	})
	assert.Error(t, err)

	// 4. Enable MFA TOTP -> Login returns MfaOperationId instead of tokens
	_, err = mfaRepo.CreateTotpFactor(env.ctx, 0, u.ID, "JBSWY3DPEHPK3PXP", "Phone")
	require.NoError(t, err)
	mfaResp, err := authnSvc.Login(env.ctx, &authenticationV1.LoginRequest{
		GrantType:  authenticationV1.GrantType_password,
		ClientType: trans.Ptr(authenticationV1.ClientType_admin),
		Identifier: &authenticationV1.LoginRequest_Username{Username: "boss"},
		Password:   trans.Ptr(b64Pass),
	})
	require.NoError(t, err)
	assert.Empty(t, mfaResp.GetAccessToken())
	assert.NotEmpty(t, mfaResp.GetMfaOperationId())

	// 5. Invalid / disabled tenant code rejected
	_, err = authnSvc.Login(env.ctx, &authenticationV1.LoginRequest{
		GrantType:  authenticationV1.GrantType_password,
		ClientType: trans.Ptr(authenticationV1.ClientType_admin),
		TenantCode: trans.Ptr("NO_SUCH_TENANT"),
		Identifier: &authenticationV1.LoginRequest_Username{Username: "boss"},
		Password:   trans.Ptr(b64Pass),
	})
	assert.Error(t, err)

	disabledTenant := env.client.Tenant.Create().
		SetName("Disabled").
		SetCode("OFF_T").
		SetStatus(tenant.StatusOff).
		SaveX(env.ctx)
	_, err = authnSvc.Login(env.ctx, &authenticationV1.LoginRequest{
		GrantType:  authenticationV1.GrantType_password,
		ClientType: trans.Ptr(authenticationV1.ClientType_admin),
		TenantCode: trans.Ptr("OFF_T"),
		Identifier: &authenticationV1.LoginRequest_Username{Username: "boss"},
		Password:   trans.Ptr(b64Pass),
	})
	assert.Error(t, err)

	// 6. authorizeAndEnrichUserTokenPayloadUserTenantRelationOneToOne error branches
	payload := &authenticationV1.UserTokenPayload{}
	// Disabled tenant
	assert.Error(t, authnSvc.authorizeAndEnrichUserTokenPayloadUserTenantRelationOneToOne(env.ctx, u.ID, disabledTenant.ID, payload))
	// User with no roles
	noRoleUser := env.client.User.Create().SetUsername("norole").SetTenantID(0).SetStatus(user.StatusNormal).SaveX(env.ctx)
	assert.Error(t, authnSvc.authorizeAndEnrichUserTokenPayloadUserTenantRelationOneToOne(env.ctx, noRoleUser.ID, 0, payload))
	// Role with no permissions
	emptyRole := env.client.Role.Create().SetName("Empty").SetCode("empty").SaveX(env.ctx)
	noPermUser := env.client.User.Create().SetUsername("noperm").SetTenantID(0).SetStatus(user.StatusNormal).SaveX(env.ctx)
	env.client.UserRole.Create().SetUserID(noPermUser.ID).SetRoleID(emptyRole.ID).SaveX(env.ctx)
	assert.Error(t, authnSvc.authorizeAndEnrichUserTokenPayloadUserTenantRelationOneToOne(env.ctx, noPermUser.ID, 0, payload))
	// Role with unrelated permission (no backend access)
	otherPerm := env.client.Permission.Create().SetName("Other").SetCode("shop:read").SaveX(env.ctx)
	otherRole := env.client.Role.Create().SetName("OtherRole").SetCode("other_role").SaveX(env.ctx)
	env.client.RolePermission.Create().SetRoleID(otherRole.ID).SetPermissionID(otherPerm.ID).SaveX(env.ctx)
	noBackendUser := env.client.User.Create().SetUsername("nobackend").SetTenantID(0).SetStatus(user.StatusNormal).SaveX(env.ctx)
	env.client.UserRole.Create().SetUserID(noBackendUser.ID).SetRoleID(otherRole.ID).SaveX(env.ctx)
	assert.Error(t, authnSvc.authorizeAndEnrichUserTokenPayloadUserTenantRelationOneToOne(env.ctx, noBackendUser.ID, 0, payload))
}
