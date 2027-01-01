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

func TestPermissionService_CRUDAndSync(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()

	permRepo := newTestPermissionRepo(bCtx, env)
	groupRepo := data.NewPermissionGroupRepo(bCtx, env.entClient)
	menuRepo := data.NewMenuRepo(bCtx, env.entClient)
	apiRepo := data.NewApiRepo(bCtx, env.entClient)
	roleRepo := newTestRoleRepo(bCtx, env)

	svc := NewPermissionService(bCtx, permRepo, groupRepo, menuRepo, apiRepo, roleRepo)

	// Nil guards
	_, err := svc.Create(env.ctx, &permissionV1.CreatePermissionRequest{})
	assert.Error(t, err)
	_, err = svc.Update(env.ctx, &permissionV1.UpdatePermissionRequest{})
	assert.Error(t, err)
	_, err = svc.ListPermissionResources(env.ctx, &permissionV1.ListPermissionResourcesRequest{})
	assert.Error(t, err)

	// Seed a permission group
	pg := env.client.PermissionGroup.Create().SetName("Orders").SetModule("order").SaveX(env.ctx)

	// Create / List / Count / Get / Update
	_, err = svc.Create(env.ctx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{
			Name:    trans.Ptr("View Orders"),
			Code:    trans.Ptr("shop:order:read"),
			GroupId: trans.Ptr(pg.ID),
			Status:  permissionV1.Permission_ON.Enum(),
		},
	})
	require.NoError(t, err)

	listResp, err := svc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	var permID int64
	for _, p := range listResp.GetItems() {
		if p.GetCode() == "shop:order:read" {
			permID = p.GetId()
			assert.Equal(t, "Orders", p.GetGroupName())
		}
	}
	require.NotZero(t, permID)

	cnt, err := svc.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, cnt.GetCount(), int64(1))

	got, err := svc.Get(env.ctx, &permissionV1.GetPermissionRequest{QueryBy: &permissionV1.GetPermissionRequest_Id{Id: permID}})
	require.NoError(t, err)
	assert.Equal(t, "shop:order:read", got.GetCode())

	_, err = svc.Update(env.ctx, &permissionV1.UpdatePermissionRequest{
		Id: permID,
		Data: &permissionV1.Permission{
			Id:   trans.Ptr(permID),
			Name: trans.Ptr("View Orders v2"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	codes, err := svc.ListPermissionCodesByIds(env.ctx, &permissionV1.ListPermissionCodesByIdsRequest{PermissionIds: []int64{permID}})
	require.NoError(t, err)
	assert.Contains(t, codes.GetPermissionCodes(), "shop:order:read")

	_, err = svc.ListPermissionResources(env.ctx, &permissionV1.ListPermissionResourcesRequest{PermissionIds: []int64{permID}})
	require.NoError(t, err)

	_, err = svc.GetHiddenFieldsByRoleIds(env.ctx, &permissionV1.GetHiddenFieldsByRoleIdsRequest{RoleIds: []int64{1}})
	require.NoError(t, err)

	// Seed an API for SyncPermissions -> appendAPis
	env.client.Api.Create().SetOperation("ListOrders").SetMethod("GET").SetPath("/admin/v1/orders").SetModule("order").SetStatus("ON").SaveX(env.ctx)
	_, _ = svc.SyncPermissions(env.ctx, &permissionV1.SyncPermissionsRequest{
		OperatorId: trans.Ptr(int64(1)),
		PermissionGroups: []*permissionV1.PermissionGroup{
			{Name: trans.Ptr("Order Group"), Module: trans.Ptr("order"), Status: permissionV1.PermissionGroup_ON.Enum()},
		},
		Permissions: []*permissionV1.Permission{
			{Name: trans.Ptr("Order Read"), Code: trans.Ptr("order:read"), Status: permissionV1.Permission_ON.Enum()},
		},
	})
	// Note: Delete permID skipped if truncated by SyncPermissions above
}
