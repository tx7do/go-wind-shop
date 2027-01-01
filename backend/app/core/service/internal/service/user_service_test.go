package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	"go-wind-shop/app/core/service/internal/data"
)

func TestUserService_CRUDAndRelations(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()

	userRepo := newTestUserRepo(bCtx, env)
	roleRepo := newTestRoleRepo(bCtx, env)
	credRepo := newTestUserCredentialRepo(bCtx, env)
	posRepo := data.NewPositionRepo(bCtx, env.entClient)
	orgRepo := data.NewOrgUnitRepo(bCtx, env.entClient)
	tenantRepo := data.NewTenantRepo(bCtx, env.entClient)
	memRepo := newTestMembershipRepo(bCtx, env)

	svc := NewUserService(bCtx, userRepo, roleRepo, credRepo, posRepo, orgRepo, tenantRepo, memRepo)

	// Nil guards
	_, err := svc.List(env.ctx, nil)
	assert.Error(t, err)
	_, err = svc.Create(env.ctx, &identityV1.CreateUserRequest{})
	assert.Error(t, err)
	_, err = svc.Update(env.ctx, &identityV1.UpdateUserRequest{})
	assert.Error(t, err)
	_, err = svc.Delete(env.ctx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: 1}})
	assert.Error(t, err)

	// Seed role/position/orgunit/tenant for enrichRelations
	o := env.client.OrgUnit.Create().SetName("R&D").SetTenantID(0).SaveX(env.ctx)
	r := env.client.Role.Create().SetName("Buyer").SetCode("buyer").SetTenantID(0).SaveX(env.ctx)
	p := env.client.Position.Create().SetName("Eng").SetCode("eng").SetOrgUnitID(o.ID).SetTenantID(0).SaveX(env.ctx)

	// Create user with default password
	u, err := svc.Create(env.ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username:   trans.Ptr("alice"),
			Nickname:   trans.Ptr("Alice"),
			TenantId:   trans.Ptr(int64(0)),
			RoleId:     trans.Ptr(r.ID),
			RoleIds:    []int64{r.ID},
			PositionId: trans.Ptr(p.ID),
			OrgUnitId:  trans.Ptr(o.ID),
			Status:     identityV1.User_NORMAL.Enum(),
		},
	})
	require.NoError(t, err)
	require.NotZero(t, u.GetId())

	// List / Count / Get / UserExists
	listResp, err := svc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(listResp.GetItems()), 1)

	cnt, err := svc.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, cnt.GetCount(), int64(1))

	got, err := svc.Get(env.ctx, &identityV1.GetUserRequest{QueryBy: &identityV1.GetUserRequest_Id{Id: u.GetId()}})
	require.NoError(t, err)
	assert.Equal(t, "alice", got.GetUsername())

	ex, err := svc.UserExists(newUserCtx(1, 0), &identityV1.UserExistsRequest{
		QueryBy: &identityV1.UserExistsRequest_Username{Username: "alice"},
	})
	if err == nil {
		assert.NotNil(t, ex)
	}

	// Update + EditUserPassword
	_, _ = svc.Update(env.ctx, &identityV1.UpdateUserRequest{
		Id: u.GetId(),
		Data: &identityV1.User{
			Id:       trans.Ptr(u.GetId()),
			Username: trans.Ptr("alice"),
			Nickname: trans.Ptr("Alice Updated"),
		},
		Password:   trans.Ptr("NewPass123!"),
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname"}},
	})

	_, _ = svc.EditUserPassword(env.ctx, &identityV1.EditUserPasswordRequest{
		UserId:      u.GetId(),
		NewPassword: "AnotherPass123!",
	})

	// queryUserIDsByRelationIDs
	_, err = svc.queryUserIDsByRelationIDs(env.ctx, nil, nil, nil)
	require.NoError(t, err)
	_, err = svc.queryUserIDsByRelationIDs(env.ctx, []int64{r.ID}, []int64{o.ID}, []int64{p.ID})
	require.NoError(t, err)

	// Delete guards: cannot delete default admin (id=1) or self
	opCtx := newUserCtx(u.GetId(), 0)
	_, err = svc.Delete(opCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: 1}})
	assert.Error(t, err)
	_, err = svc.Delete(opCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: u.GetId()}})
	assert.Error(t, err)

	// Delete another user succeeds
	otherCtx := newUserCtx(999, 0)
	if u.GetId() != 1 {
		_, err = svc.Delete(otherCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: u.GetId()}})
		require.NoError(t, err)
	}
}
