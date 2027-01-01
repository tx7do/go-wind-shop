package data

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
	"go-wind-shop/app/core/service/internal/data/ent/plan"
	"go-wind-shop/app/core/service/internal/data/ent/planmodule"
	"go-wind-shop/app/core/service/internal/data/ent/planquota"
	"go-wind-shop/app/core/service/internal/data/ent/tenant"
)

func TestPermissionGroupRepo_CRUD(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := env.ctx
	repo := NewPermissionGroupRepo(env.bctx, env.entClient)

	// Nil guards
	_, err := repo.List(ctx, nil, false)
	assert.Error(t, err)
	_, err = repo.Get(ctx, nil)
	assert.Error(t, err)
	_, err = repo.Create(ctx, nil)
	assert.Error(t, err)
	_, err = repo.BatchCreate(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, repo.Update(ctx, nil))
	assert.Error(t, repo.Delete(ctx, nil))

	root, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{
			Name:      trans.String("System"),
			Module:    trans.String("sys"),
			Status:    permissionV1.PermissionGroup_ON.Enum(),
			SortOrder: trans.Ptr(uint32(1)),
		},
	})
	require.NoError(t, err)
	child, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{
			Name:     trans.String("Users"),
			Module:   trans.String("biz"),
			ParentId: trans.Ptr(root.GetId()),
			Status:   permissionV1.PermissionGroup_ON.Enum(),
		},
	})
	require.NoError(t, err)

	batch, err := repo.BatchCreate(ctx, []*permissionV1.PermissionGroup{
		{Name: trans.String("Batch1"), Module: trans.String("biz"), Status: permissionV1.PermissionGroup_ON.Enum()},
	})
	require.NoError(t, err)
	assert.Len(t, batch, 1)

	cnt, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 3, cnt)

	ex, err := repo.IsExist(ctx, root.GetId())
	require.NoError(t, err)
	assert.True(t, ex)

	got, err := repo.Get(ctx, &permissionV1.GetPermissionGroupRequest{QueryBy: &permissionV1.GetPermissionGroupRequest_Id{Id: root.GetId()}})
	require.NoError(t, err)
	assert.Equal(t, "System", got.GetName())

	listFlat, err := repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)}, false)
	require.NoError(t, err)
	assert.Equal(t, int64(3), listFlat.GetTotal())

	listTree, err := repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)}, true)
	require.NoError(t, err)
	assert.NotEmpty(t, listTree.GetItems())

	// buildPermissionGroupTree helper directly
	tree := repo.buildPermissionGroupTree(listFlat.GetItems(), 0)
	assert.NotEmpty(t, tree)

	byIDs, err := repo.ListByIDs(ctx, []int64{root.GetId(), child.GetId()})
	require.NoError(t, err)
	assert.Len(t, byIDs, 2)
	emptyIDs, err := repo.ListByIDs(ctx, nil)
	require.NoError(t, err)
	assert.Empty(t, emptyIDs)

	require.NoError(t, repo.Update(ctx, &permissionV1.UpdatePermissionGroupRequest{
		Id:         child.GetId(),
		Data:       &permissionV1.PermissionGroup{Name: trans.String("Users V2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))
	require.NoError(t, repo.Update(ctx, &permissionV1.UpdatePermissionGroupRequest{
		Id:           99999,
		AllowMissing: trans.Bool(true),
		Data:         &permissionV1.PermissionGroup{Id: trans.Ptr(int64(99999)), Name: trans.String("Created"), Module: trans.String("biz"), Status: permissionV1.PermissionGroup_ON.Enum()},
	}))

	require.NoError(t, repo.UpdateParentIDs(ctx, nil))
	require.NoError(t, repo.UpdateParentIDs(ctx, map[int64]int64{batch[0].GetId(): root.GetId()}))

	require.NoError(t, repo.Delete(ctx, &permissionV1.DeletePermissionGroupRequest{QueryBy: &permissionV1.DeletePermissionGroupRequest_Id{Id: batch[0].GetId()}}))
	require.NoError(t, repo.TruncateBizGroup(ctx))
	require.NoError(t, repo.Truncate(ctx))
}

func TestPlanRepos_CRUD(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := env.ctx

	planRepo := NewPlanRepo(env.bctx, env.entClient)
	modRepo := NewPlanModuleRepo(env.bctx, env.entClient)
	quotaRepo := NewPlanQuotaRepo(env.bctx, env.entClient)

	// PlanRepo nil guards
	_, err := planRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = planRepo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, planRepo.Create(ctx, nil))
	assert.Error(t, planRepo.Update(ctx, nil))
	assert.Error(t, planRepo.Delete(ctx, 0))

	require.NoError(t, planRepo.Create(ctx, &identityV1.CreatePlanRequest{
		Data: &identityV1.Plan{
			Name:              trans.String("Pro"),
			Version:           identityV1.Plan_STANDARD.Enum(),
			ExpiryPolicy:      identityV1.Plan_FREEZE.Enum(),
			DataRetentionDays: trans.Ptr(uint32(30)),
			Description:       trans.String("Pro plan"),
		},
	}))
	// Duplicate name returns 400
	assert.Error(t, planRepo.Create(ctx, &identityV1.CreatePlanRequest{
		Data: &identityV1.Plan{Name: trans.String("Pro"), Version: identityV1.Plan_STANDARD.Enum()},
	}))

	plans, err := planRepo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	require.Equal(t, int64(1), plans.GetTotal())
	planID := plans.GetItems()[0].GetId()

	pcnt, err := planRepo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, 1, pcnt)
	pex, err := planRepo.IsExist(ctx, planID)
	require.NoError(t, err)
	assert.True(t, pex)
	pgot, err := planRepo.Get(ctx, &identityV1.GetPlanRequest{QueryBy: &identityV1.GetPlanRequest_Id{Id: planID}})
	require.NoError(t, err)
	assert.Equal(t, "Pro", pgot.GetName())

	require.NoError(t, planRepo.Update(ctx, &identityV1.UpdatePlanRequest{
		Id:         planID,
		Data:       &identityV1.Plan{Description: trans.String("Pro V2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"description"}},
	}))
	require.NoError(t, planRepo.Update(ctx, &identityV1.UpdatePlanRequest{
		Id:           8888,
		AllowMissing: trans.Bool(true),
		Data:         &identityV1.Plan{Id: trans.Ptr(int64(8888)), Name: trans.String("Enterprise"), Version: identityV1.Plan_ENTERPRISE.Enum()},
	}))

	// --- PlanModuleRepo ---
	_, err = modRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = modRepo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, modRepo.Create(ctx, nil))
	assert.Error(t, modRepo.Update(ctx, nil))
	assert.Error(t, modRepo.Delete(ctx, 0))

	require.NoError(t, modRepo.Create(ctx, &identityV1.CreatePlanModuleRequest{
		Data: &identityV1.PlanModule{
			PlanId: trans.Ptr(planID),
			Module: identityV1.Module_DASHBOARD.Enum(),
		},
	}))
	mods, err := modRepo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	require.Equal(t, int64(1), mods.GetTotal())
	modID := mods.GetItems()[0].GetId()
	mcnt, err := modRepo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, mcnt)
	mex, err := modRepo.IsExist(ctx, modID)
	require.NoError(t, err)
	assert.True(t, mex)
	_, err = modRepo.Get(ctx, &identityV1.GetPlanModuleRequest{QueryBy: &identityV1.GetPlanModuleRequest_Id{Id: modID}})
	require.NoError(t, err)
	require.NoError(t, modRepo.Update(ctx, &identityV1.UpdatePlanModuleRequest{
		Id:         modID,
		Data:       &identityV1.PlanModule{Module: identityV1.Module_OPM.Enum()},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"module"}},
	}))
	modMap, err := modRepo.ListModulesByPlanId(ctx, planID)
	require.NoError(t, err)
	assert.True(t, modMap[identityV1.Module_OPM])
	modNil, err := modRepo.ListModulesByPlanId(ctx, 0)
	require.NoError(t, err)
	assert.Nil(t, modNil)
	require.NoError(t, modRepo.Delete(ctx, modID))
	assert.Error(t, modRepo.Delete(ctx, modID))

	// mapEntModuleToProto coverage
	for _, m := range []planmodule.Module{
		planmodule.ModuleDashboard, planmodule.ModuleOpm, planmodule.ModuleSystem,
		planmodule.ModuleDict, planmodule.ModuleTenant, planmodule.ModulePermission,
		planmodule.ModuleLog, planmodule.ModuleInternalMessage, planmodule.ModuleFile,
		planmodule.ModuleTask, planmodule.Module("UNKNOWN"),
	} {
		_ = mapEntModuleToProto(m)
	}

	// --- PlanQuotaRepo ---
	_, err = quotaRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = quotaRepo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, quotaRepo.Create(ctx, nil))
	assert.Error(t, quotaRepo.Update(ctx, nil))
	assert.Error(t, quotaRepo.Delete(ctx, 0))

	require.NoError(t, quotaRepo.Create(ctx, &identityV1.CreatePlanQuotaRequest{
		Data: &identityV1.PlanQuota{
			PlanId:     trans.Ptr(planID),
			QuotaType:  identityV1.PlanQuota_USER_LIMIT.Enum(),
			QuotaValue: trans.Ptr(uint64(100)),
		},
	}))
	quotas, err := quotaRepo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	require.Equal(t, int64(1), quotas.GetTotal())
	quotaID := quotas.GetItems()[0].GetId()
	qcnt, err := quotaRepo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, qcnt)
	qex, err := quotaRepo.IsExist(ctx, quotaID)
	require.NoError(t, err)
	assert.True(t, qex)
	_, err = quotaRepo.Get(ctx, &identityV1.GetPlanQuotaRequest{QueryBy: &identityV1.GetPlanQuotaRequest_Id{Id: quotaID}})
	require.NoError(t, err)
	require.NoError(t, quotaRepo.Update(ctx, &identityV1.UpdatePlanQuotaRequest{
		Id:         quotaID,
		Data:       &identityV1.PlanQuota{QuotaValue: trans.Ptr(uint64(200))},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"quota_value"}},
	}))
	require.NoError(t, quotaRepo.Delete(ctx, quotaID))
	assert.Error(t, quotaRepo.Delete(ctx, quotaID))

	require.NoError(t, planRepo.Delete(ctx, 8888))
	require.NoError(t, planRepo.Delete(ctx, planID))
}

func TestTenantUsageRepo_UsageExpiryCleanup(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := env.ctx
	repo := NewTenantUsageRepo(env.bctx, env.entClient, nil)

	p, err := env.client.Plan.Create().
		SetName("TestPlan").
		SetExpiryPolicy(plan.ExpiryPolicyBlockLogin).
		Save(ctx)
	require.NoError(t, err)
	_, err = env.client.PlanQuota.Create().
		SetPlanID(p.ID).
		SetQuotaType(planquota.QuotaTypeUserLimit).
		SetQuotaValue(50).
		Save(ctx)
	require.NoError(t, err)

	past := time.Now().Add(-time.Hour)
	tn, err := env.client.Tenant.Create().
		SetName("Acme").
		SetCode("acme").
		SetStatus(tenant.StatusOn).
		SetPlanID(p.ID).
		SetExpiredAt(past).
		Save(ctx)
	require.NoError(t, err)

	_, err = env.client.User.Create().SetTenantID(tn.ID).SetUsername("u1").Save(ctx)
	require.NoError(t, err)
	_, err = env.client.File.Create().SetTenantID(tn.ID).SetSize(1024).SetSaveFileName("a.txt").Save(ctx)
	require.NoError(t, err)
	_, err = env.client.ApiAuditLog.Create().SetTenantID(tn.ID).Save(ctx)
	require.NoError(t, err)

	usage, err := repo.GetUsage(ctx, tn.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), usage.GetUserCount())
	assert.Equal(t, int64(1024), usage.GetStorageUsedBytes())
	assert.Equal(t, int64(1), usage.GetApiCallCount())
	assert.Len(t, usage.GetQuotas(), 1)

	_, err = repo.GetUsage(ctx, 999999)
	assert.Error(t, err)

	for _, qt := range []planquota.QuotaType{
		planquota.QuotaTypeUserLimit, planquota.QuotaTypeStorage,
		planquota.QuotaTypeApiCall, planquota.QuotaTypeAiTokens, planquota.QuotaType("X"),
	} {
		_ = mapEntQuotaTypeToProto(qt)
	}

	enforced, err := repo.EnforceExpiryPolicies(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, enforced)

	require.NoError(t, repo.CleanupTenantData(ctx, tn.ID))
	tnAfter, err := env.client.Tenant.Get(ctx, tn.ID)
	require.NoError(t, err)
	assert.Equal(t, tenant.StatusOff, *tnAfter.Status)
}
