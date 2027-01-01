package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
	"go-wind-shop/app/core/service/internal/data"
)

func TestRoleService_CRUDHierarchyAndQueries(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()

	roleRepo := newTestRoleRepo(bCtx, env)
	tenantRepo := data.NewTenantRepo(bCtx, env.entClient)
	userRoleRepo := data.NewUserRoleRepo(bCtx, env.entClient)
	svc := NewRoleService(bCtx, roleRepo, tenantRepo, userRoleRepo)

	// Nil guards
	_, err := svc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(env.ctx, nil)
	assert.Error(t, err)

	// hasMaskPath helper
	assert.True(t, hasMaskPath(nil, "parent_id"))
	assert.True(t, hasMaskPath(&fieldmaskpb.FieldMask{Paths: []string{"parent_id"}}, "parent_id"))
	assert.False(t, hasMaskPath(&fieldmaskpb.FieldMask{Paths: []string{"name"}}, "parent_id"))

	// Create parent role
	_, err = svc.Create(env.ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name:     trans.Ptr("Parent Role"),
			Code:     trans.Ptr("parent_role"),
			TenantId: trans.Ptr(int64(0)),
			Status:   permissionV1.Role_ON.Enum(),
		},
	})
	require.NoError(t, err)

	listResp, err := svc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.NotEmpty(t, listResp.GetItems())

	var parentID int64
	for _, r := range listResp.GetItems() {
		if r.GetCode() == "parent_role" {
			parentID = r.GetId()
			break
		}
	}
	require.NotZero(t, parentID)

	// Create child role referencing parent
	_, err = svc.Create(env.ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name:     trans.Ptr("Child Role"),
			Code:     trans.Ptr("child_role"),
			TenantId: trans.Ptr(int64(0)),
			ParentId: trans.Ptr(parentID),
			Status:   permissionV1.Role_ON.Enum(),
		},
	})
	require.NoError(t, err)

	allRoles, err := svc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	var childID int64
	for _, r := range allRoles.GetItems() {
		if r.GetCode() == "child_role" {
			childID = r.GetId()
			break
		}
	}
	require.NotZero(t, childID)
	_, _ = svc.GetRolesByRoleCodes(newUserCtx(1, 0), &permissionV1.GetRolesByRoleCodesRequest{RoleCodes: []string{"child_role"}})

	// Cross-tenant parent binding must fail
	_, err = svc.Create(env.ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name:     trans.Ptr("Bad Cross"),
			Code:     trans.Ptr("bad_cross"),
			TenantId: trans.Ptr(int64(99)),
			ParentId: trans.Ptr(parentID),
			Status:   permissionV1.Role_ON.Enum(),
		},
	})
	assert.Error(t, err)

	// Circular hierarchy must fail
	_, err = svc.Update(env.ctx, &permissionV1.UpdateRoleRequest{
		Id: parentID,
		Data: &permissionV1.Role{
			Id:       trans.Ptr(parentID),
			ParentId: trans.Ptr(childID),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"parent_id"}},
	})
	assert.Error(t, err)

	// Normal Update, Get, Count, Query helpers
	_, err = svc.Update(env.ctx, &permissionV1.UpdateRoleRequest{
		Id: childID,
		Data: &permissionV1.Role{
			Id:   trans.Ptr(childID),
			Name: trans.Ptr("Child Role v2"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	got, err := svc.Get(env.ctx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Id{Id: childID}})
	require.NoError(t, err)
	assert.Equal(t, "Child Role v2", got.GetName())
	assert.Equal(t, "Parent Role", got.GetParentName())

	cnt, err := svc.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, cnt.GetCount(), int64(2))

	codes, err := svc.GetRoleCodesByRoleIds(env.ctx, &permissionV1.GetRoleCodesByRoleIdsRequest{RoleIds: []int64{parentID, childID}})
	require.NoError(t, err)
	assert.Contains(t, codes.GetRoleCodes(), "parent_role")

	byIDs, err := svc.GetRolesByRoleIds(env.ctx, &permissionV1.GetRolesByRoleIdsRequest{RoleIds: []int64{parentID}})
	require.NoError(t, err)
	assert.Len(t, byIDs.GetItems(), 1)

	_, err = svc.ListPermissionIds(env.ctx, &permissionV1.ListPermissionIdsRequest{QueryBy: &permissionV1.ListPermissionIdsRequest_RoleId{RoleId: parentID}})
	require.NoError(t, err)
	_, _ = svc.ListPermissionIds(newUserCtx(1, 0), &permissionV1.ListPermissionIdsRequest{QueryBy: &permissionV1.ListPermissionIdsRequest_RoleCode{RoleCode: "parent_role"}})
	_, err = svc.ListPermissionIds(env.ctx, &permissionV1.ListPermissionIdsRequest{QueryBy: &permissionV1.ListPermissionIdsRequest_UserId{UserId: 1}})
	require.NoError(t, err)
	_, _ = svc.ListPermissionIds(newUserCtx(1, 0), &permissionV1.ListPermissionIdsRequest{RoleIds: []int64{parentID}, RoleCodes: []string{"parent_role"}})

	_, err = svc.ListUserRoleIDs(env.ctx, &permissionV1.ListUserRoleIDsRequest{QueryBy: &permissionV1.ListUserRoleIDsRequest_UserId{UserId: 1}})
	require.NoError(t, err)

	_, err = svc.Delete(env.ctx, &permissionV1.DeleteRoleRequest{QueryBy: &permissionV1.DeleteRoleRequest_Id{Id: childID}})
	require.NoError(t, err)
}
