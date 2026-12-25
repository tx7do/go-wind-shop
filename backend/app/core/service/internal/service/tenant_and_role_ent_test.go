package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
	scriptV1 "go-wind-shop/api/gen/go/script/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent/tenant"
)

// Regression test for BUG-43: TenantRepo.BeginTx cleanup must roll back when the
// caller passes a non-nil error (previously it captured BeginTx's own nil err and
// always committed half-written transactions).
func TestTenantRepo_BeginTx_RollbackOnErrorAndCommitOnNil(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	repo := data.NewTenantRepo(bCtx, env.entClient)

	// 1. Passing non-nil error to cleanup must roll back
	tx1, cleanup1, err := repo.BeginTx(env.ctx)
	require.NoError(t, err)
	tx1.Tenant.Create().
		SetName("Rollback Tenant").
		SetCode("RB-001").
		SetCreatedAt(time.Now()).
		ExecX(env.ctx)
	cleanup1(errors.New("simulated failure in CreateTenantWithAdminUser"))

	cnt, err := env.client.Tenant.Query().Where(tenant.CodeEQ("RB-001")).Count(env.ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, cnt, "tenant must be rolled back when cleanup receives error")

	// 2. Passing nil error to cleanup must commit
	tx2, cleanup2, err := repo.BeginTx(env.ctx)
	require.NoError(t, err)
	tx2.Tenant.Create().
		SetName("Commit Tenant").
		SetCode("CM-001").
		SetCreatedAt(time.Now()).
		ExecX(env.ctx)
	cleanup2(nil)

	cnt, err = env.client.Tenant.Query().Where(tenant.CodeEQ("CM-001")).Count(env.ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt, "tenant must be committed when cleanup receives nil")
}

func TestTenantRolePlanScript_GuardsAndHelpers(t *testing.T) {
	ctx := context.Background()

	tSvc := NewTenantService(newTestBootstrapContext(), nil, nil, nil, nil, nil)
	_, err := tSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = tSvc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = tSvc.CreateTenantWithAdminUser(ctx, nil)
	assert.Error(t, err)
	_, err = tSvc.GetUsage(ctx, nil)
	assert.Error(t, err)
	_, err = tSvc.CleanupData(ctx, nil)
	assert.Error(t, err)

	rSvc := &RoleService{}
	_, err = rSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = rSvc.Update(ctx, nil)
	assert.Error(t, err)

	// hasMaskPath helper
	assert.True(t, hasMaskPath(nil, "parent_id"))
	mask := &fieldmaskpb.FieldMask{Paths: []string{"name", "parentId"}}
	assert.True(t, hasMaskPath(mask, "parent_id", "parentId"))
	assert.False(t, hasMaskPath(mask, "permissions"))

	pSvc := &PlanService{}
	_, err = pSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = pSvc.Update(ctx, nil)
	assert.Error(t, err)

	sSvc := &ScriptService{}
	_, err = sSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = sSvc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = sSvc.Delete(ctx, nil)
	assert.Error(t, err)
	_, err = sSvc.TestRun(ctx, nil)
	assert.Error(t, err)

	// Ensure unused imports referenced if needed
	_ = (*identityV1.CreateTenantRequest)(nil)
	_ = (*permissionV1.CreateRoleRequest)(nil)
	_ = (*scriptV1.CreateScriptRequest)(nil)
}
