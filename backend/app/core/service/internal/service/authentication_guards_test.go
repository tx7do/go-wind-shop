package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	"go-wind-shop/pkg/constants"
)

func TestAuthenticationHelpers_NormalizeContainsFillAdmin(t *testing.T) {
	// normalizeLoginVerifyError hides user-existence/freeze distinctions
	for _, err := range []error{
		authenticationV1.ErrorUserNotFound("not found"),
		authenticationV1.ErrorUserFreeze("frozen"),
		authenticationV1.ErrorInvalidPassword("bad pwd"),
	} {
		out := normalizeLoginVerifyError(err)
		assert.True(t, authenticationV1.IsInvalidPassword(out))
		assert.Contains(t, out.Error(), "invalid username or password")
	}
	other := errors.New("db timeout")
	assert.Equal(t, other, normalizeLoginVerifyError(other))

	// containsPermission
	assert.True(t, containsPermission([]string{"a", "b"}, "b"))
	assert.False(t, containsPermission([]string{"a", "b"}, "c"))
	assert.False(t, containsPermission(nil, "a"))

	// fillAdminFlags
	p := &authenticationV1.UserTokenPayload{}
	fillAdminFlags(p, []string{constants.PlatformAdminRoleCode, constants.TenantAdminRoleCode})
	assert.True(t, p.GetIsPlatformAdmin())
	assert.True(t, p.GetIsTenantAdmin())

	p2 := &authenticationV1.UserTokenPayload{}
	fillAdminFlags(p2, []string{"customer"})
	assert.False(t, p2.GetIsPlatformAdmin())
	assert.False(t, p2.GetIsTenantAdmin())

	// doGrantTypeClientCredentials unsupported
	svc := &AuthenticationService{}
	_, err := svc.Login(context.Background(), &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_client_credentials,
	})
	assert.Error(t, err)
	assert.True(t, authenticationV1.IsInvalidGrantType(err))

	_, err = svc.Login(context.Background(), &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType(99),
	})
	assert.Error(t, err)
	assert.True(t, authenticationV1.IsInvalidGrantType(err))
}
