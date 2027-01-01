package service

import (
	"context"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	appViewer "go-wind-shop/pkg/entgo/viewer"
	"go-wind-shop/pkg/middleware/auth"

	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"go-wind-shop/app/core/service/internal/data"
)

func newAuthTestCtx(userId, tenantId int64) context.Context {
	v := appViewer.NewUserViewer(userId, tenantId, 0, "", 0)
	ctx := viewer.WithContext(context.Background(), v)
	return auth.NewContext(ctx, &authenticationV1.UserTokenPayload{
		UserId:   userId,
		TenantId: trans.Ptr(tenantId),
	})
}

func newTestMembershipRepo(bCtx *bootstrap.Context, env *testEntEnv) *data.MembershipRepo {
	return data.NewMembershipRepo(
		bCtx,
		env.entClient,
		data.NewMembershipRoleRepo(bCtx, env.entClient),
		data.NewMembershipPositionRepo(bCtx, env.entClient),
		data.NewMembershipOrgUnitRepo(bCtx, env.entClient),
	)
}

func newTestUserCredentialRepo(bCtx *bootstrap.Context, env *testEntEnv) *data.UserCredentialRepo {
	return data.NewUserCredentialRepo(bCtx, env.entClient, password.NewBCryptCrypto())
}

func newTestUserRepo(bCtx *bootstrap.Context, env *testEntEnv) data.UserRepo {
	return data.NewUserRepo(
		bCtx,
		env.entClient,
		data.NewUserRoleRepo(bCtx, env.entClient),
		data.NewUserOrgUnitRepo(bCtx, env.entClient),
		data.NewUserPositionRepo(bCtx, env.entClient),
		newTestMembershipRepo(bCtx, env),
	)
}

func newTestPermissionRepo(bCtx *bootstrap.Context, env *testEntEnv) *data.PermissionRepo {
	return data.NewPermissionRepo(
		bCtx,
		env.entClient,
		data.NewPermissionApiRepo(bCtx, env.entClient),
		data.NewPermissionMenuRepo(bCtx, env.entClient),
	)
}

func newTestRoleRepo(bCtx *bootstrap.Context, env *testEntEnv) *data.RoleRepo {
	return data.NewRoleRepo(
		bCtx,
		env.entClient,
		data.NewRolePermissionRepo(bCtx, env.entClient),
		newTestPermissionRepo(bCtx, env),
		data.NewRoleMetadataRepo(bCtx, env.entClient),
		data.NewUserRoleRepo(bCtx, env.entClient),
	)
}
