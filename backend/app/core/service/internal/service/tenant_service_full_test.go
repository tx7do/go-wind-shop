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

func TestTenantService_FullCRUDAndRelations(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()

	tenantRepo := data.NewTenantRepo(bCtx, env.entClient)
	tenantUsageRepo := data.NewTenantUsageRepo(bCtx, env.entClient, nil)
	userRepo := newTestUserRepo(bCtx, env)
	credRepo := newTestUserCredentialRepo(bCtx, env)
	roleRepo := newTestRoleRepo(bCtx, env)
	svc := NewTenantService(bCtx, tenantRepo, tenantUsageRepo, userRepo, credRepo, roleRepo)

	_, err := svc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(env.ctx, nil)
	assert.Error(t, err)
	_, err = svc.GetUsage(env.ctx, nil)
	assert.Error(t, err)
	_, err = svc.CleanupData(env.ctx, nil)
	assert.Error(t, err)

	admin := env.client.User.Create().SetUsername("tadmin").SetTenantID(0).SaveX(env.ctx)

	created, err := svc.Create(env.ctx, &identityV1.CreateTenantRequest{
		Data: &identityV1.Tenant{
			Name:        trans.Ptr("Acme"),
			Code:        trans.Ptr("acme"),
			AdminUserId: trans.Ptr(admin.ID),
			Status:      identityV1.Tenant_ON.Enum(),
		},
	})
	require.NoError(t, err)
	require.NotZero(t, created.GetId())

	listResp, err := svc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Len(t, listResp.GetItems(), 1)
	assert.Equal(t, "tadmin", listResp.GetItems()[0].GetAdminUserName())

	cnt, err := svc.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), cnt.GetCount())

	got, err := svc.Get(env.ctx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Id{Id: created.GetId()}})
	require.NoError(t, err)
	assert.Equal(t, "Acme", got.GetName())

	ex, err := svc.TenantExists(env.ctx, &identityV1.TenantExistsRequest{Code: "acme", Name: "Acme"})
	require.NoError(t, err)
	assert.NotNil(t, ex)

	_, err = svc.Update(env.ctx, &identityV1.UpdateTenantRequest{
		Id: created.GetId(),
		Data: &identityV1.Tenant{
			Id:   trans.Ptr(created.GetId()),
			Name: trans.Ptr("Acme Corp"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	_, err = svc.GetUsage(env.ctx, &identityV1.GetTenantUsageRequest{Id: created.GetId()})
	require.NoError(t, err)

	_, err = svc.CleanupData(env.ctx, &identityV1.CleanupTenantDataRequest{Id: created.GetId()})
	require.NoError(t, err)

	_, err = svc.Delete(env.ctx, &identityV1.DeleteTenantRequest{QueryBy: &identityV1.DeleteTenantRequest_Id{Id: created.GetId()}})
	require.NoError(t, err)
}
