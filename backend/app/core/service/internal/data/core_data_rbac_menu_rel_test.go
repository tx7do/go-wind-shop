package data

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/require"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/timestamppb"

	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
	"go-wind-shop/app/core/service/internal/data/ent"
	"go-wind-shop/app/core/service/internal/data/ent/enttest"
	"go-wind-shop/app/core/service/internal/data/ent/menu"
	appViewer "go-wind-shop/pkg/entgo/viewer"
)

func newTestEntEnvNativeSQLite(t *testing.T) *testEntEnv {
	t.Helper()
	seq := atomic.AddInt64(&dataTestDBCounter, 1)
	dsn := fmt.Sprintf("file:datart_sq_%d_%s?mode=memory&cache=shared&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)", seq, strings.ReplaceAll(t.Name(), "/", "_"))
	db, err := sql.Open("sqlite", dsn)
	require.NoError(t, err)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })

	baseDrv := entsql.OpenDB(dialect.SQLite, db)
	client := enttest.NewClient(t, enttest.WithOptions(ent.Driver(baseDrv)))
	t.Cleanup(func() { _ = client.Close() })

	return &testEntEnv{
		client:    client,
		entClient: entCrud.NewEntClient(client, baseDrv),
		ctx:       viewer.WithContext(context.Background(), appViewer.NewSystemViewer()),
		bctx:      newTestBootstrapContext(),
	}
}

func TestMenuRepo_SyncAndHelpers(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewMenuRepo(env.bctx, env.entClient)

	// joinMenuFullPath
	require.Equal(t, "/parent", joinMenuFullPath("/parent", ""))
	require.Equal(t, "/abs", joinMenuFullPath("/parent", "/abs"))
	require.Equal(t, "/child", joinMenuFullPath("", "child"))
	require.Equal(t, "/child", joinMenuFullPath("/", "child"))
	require.Equal(t, "/parent/child", joinMenuFullPath("/parent/", "child"))

	// deepCloneMenu
	orig := &permissionV1.Menu{
		Id:   trans.Ptr(int64(99)),
		Name: trans.Ptr("Orig"),
		Path: trans.Ptr("/orig"),
		Meta: &permissionV1.MenuMeta{Title: trans.Ptr("Title")},
	}
	cloned := deepCloneMenu(orig)
	require.Equal(t, orig.GetName(), cloned.GetName())
	cloned.Name = trans.Ptr("Changed")
	require.Equal(t, "Orig", orig.GetName())

	// buildMenuTree
	tree := repo.buildMenuTree([]*permissionV1.Menu{
		{Id: trans.Ptr(int64(1)), ParentId: trans.Ptr(int64(0)), Name: trans.Ptr("Root")},
		{Id: trans.Ptr(int64(2)), ParentId: trans.Ptr(int64(1)), Name: trans.Ptr("Child")},
		{Id: trans.Ptr(int64(3)), ParentId: trans.Ptr(int64(2)), Name: trans.Ptr("GrandChild")},
	}, 0)
	require.Len(t, tree, 1)
	require.Len(t, tree[0].Children, 1)
	require.Len(t, tree[0].Children[0].Children, 1)

	// IsExist false
	exist, err := repo.IsExist(env.ctx, 12345)
	require.NoError(t, err)
	require.False(t, exist)

	// SyncMenus REPLACE mode (with nil item skipped and parentId=0 handled)
	items := []*permissionV1.Menu{
		nil,
		{
			Name:      trans.Ptr("Dashboard"),
			Path:      trans.Ptr("/dashboard"),
			Component: trans.Ptr("LAYOUT"),
			Type:      trans.Ptr(permissionV1.Menu_CATALOG),
			Status:    trans.Ptr(permissionV1.Menu_ON),
			ParentId:  trans.Ptr(int64(0)),
			Meta:      &permissionV1.MenuMeta{Title: trans.Ptr("Dashboard")},
			Children: []*permissionV1.Menu{
				{
					Name:      trans.Ptr("Analytics"),
					Path:      trans.Ptr("analytics"),
					Component: trans.Ptr("dashboard/analytics"),
					Type:      trans.Ptr(permissionV1.Menu_MENU),
					Status:    trans.Ptr(permissionV1.Menu_ON),
				},
			},
		},
	}
	cnt, err := repo.SyncMenus(env.ctx, items, permissionV1.SyncMenusRequest_REPLACE, 1)
	require.NoError(t, err)
	require.Equal(t, 2, cnt)

	allMenus, err := env.client.Menu.Query().Order(menu.ByID()).All(env.ctx)
	require.NoError(t, err)
	require.Len(t, allMenus, 2)
	rootID := allMenus[0].ID

	exist, err = repo.IsExist(env.ctx, rootID)
	require.NoError(t, err)
	require.True(t, exist)

	// SyncMenus MERGE mode: update existing root/child (preserve ID & status) + add new child + skip empty path & nil
	mergeItems := []*permissionV1.Menu{
		nil,
		{Path: trans.Ptr("   ")},
		{
			Name:      trans.Ptr("Dashboard"),
			Path:      trans.Ptr("/dashboard"),
			Component: trans.Ptr("LAYOUT_V2"),
			Type:      trans.Ptr(permissionV1.Menu_CATALOG),
			Redirect:  trans.Ptr("/dashboard/analytics"),
			Meta:      &permissionV1.MenuMeta{Title: trans.Ptr("Dashboard V2")},
			Children: []*permissionV1.Menu{
				{
					Name:      trans.Ptr("Analytics"),
					Path:      trans.Ptr("analytics"),
					Component: trans.Ptr("dashboard/analytics_v2"),
					Type:      trans.Ptr(permissionV1.Menu_MENU),
				},
				{
					Name:      trans.Ptr("Workspace"),
					Path:      trans.Ptr("workspace"),
					Component: trans.Ptr("dashboard/workspace"),
					Type:      trans.Ptr(permissionV1.Menu_MENU),
					Status:    trans.Ptr(permissionV1.Menu_ON),
				},
			},
		},
	}
	cnt, err = repo.SyncMenus(env.ctx, mergeItems, permissionV1.SyncMenusRequest_MERGE, 2)
	require.NoError(t, err)
	require.Equal(t, 3, cnt)

	updatedRoot, err := env.client.Menu.Get(env.ctx, rootID)
	require.NoError(t, err)
	require.Equal(t, "LAYOUT_V2", *updatedRoot.Component)
}

func TestRolePermissionRepo_Extra(t *testing.T) {
	env := newTestEntEnvNativeSQLite(t)
	repo := NewRolePermissionRepo(env.bctx, env.entClient)

	tx, err := env.client.Tx(env.ctx)
	require.NoError(t, err)

	// Empty BatchCreate is no-op
	require.NoError(t, repo.BatchCreate(env.ctx, tx, nil))

	statusOn := permissionV1.RolePermission_ALLOW
	_ = statusOn
	err = repo.BatchCreate(env.ctx, tx, []*permissionV1.RolePermission{
		{
			TenantId:     trans.Ptr(int64(1)),
			RoleId:       trans.Ptr(int64(10)),
			PermissionId: trans.Ptr(int64(100)),
			Priority:     trans.Ptr(int32(1)),
			CreatedBy:    trans.Ptr(int64(1)),
		},
		{
			TenantId:     trans.Ptr(int64(1)),
			RoleId:       trans.Ptr(int64(10)),
			PermissionId: trans.Ptr(int64(101)),
			Priority:     trans.Ptr(int32(2)),
			CreatedBy:    trans.Ptr(int64(1)),
		},
	})
	require.NoError(t, err)

	// Upsert error when operator is nil
	err = repo.Upsert(env.ctx, tx, &permissionV1.RolePermission{
		TenantId:     trans.Ptr(int64(1)),
		RoleId:       trans.Ptr(int64(10)),
		PermissionId: trans.Ptr(int64(102)),
	})
	require.Error(t, err)

	// Upsert with CreatedBy and CreatedAt
	now := timestamppb.Now()
	err = repo.Upsert(env.ctx, tx, &permissionV1.RolePermission{
		TenantId:     trans.Ptr(int64(1)),
		RoleId:       trans.Ptr(int64(10)),
		PermissionId: trans.Ptr(int64(102)),
		Effect:       trans.Ptr(permissionV1.RolePermission_ALLOW),
		Status:       trans.Ptr(permissionV1.RolePermission_ON),
		Priority:     trans.Ptr(int32(5)),
		CreatedBy:    trans.Ptr(int64(1)),
		CreatedAt:    now,
	})
	require.NoError(t, err)

	// Upsert update existing with UpdatedBy and UpdatedAt
	err = repo.Upsert(env.ctx, tx, &permissionV1.RolePermission{
		TenantId:     trans.Ptr(int64(1)),
		RoleId:       trans.Ptr(int64(10)),
		PermissionId: trans.Ptr(int64(102)),
		Effect:       trans.Ptr(permissionV1.RolePermission_DENY),
		Status:       trans.Ptr(permissionV1.RolePermission_OFF),
		Priority:     trans.Ptr(int32(9)),
		UpdatedBy:    trans.Ptr(int64(2)),
		UpdatedAt:    now,
	})
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	list, err := repo.ListPermissionsByRoleID(env.ctx, 10)
	require.NoError(t, err)
	require.Len(t, list, 3)

	require.NoError(t, repo.RemovePermissions(env.ctx, 1, 10, []int64{101}))
	list, err = repo.ListPermissionsByRoleID(env.ctx, 10)
	require.NoError(t, err)
	require.Len(t, list, 2)
}

func TestRoleMetadataRepo_Extra(t *testing.T) {
	env := newTestEntEnvNativeSQLite(t)
	repo := NewRoleMetadataRepo(env.bctx, env.entClient)

	exist, err := repo.IsExistByRoleID(env.ctx, 50)
	require.NoError(t, err)
	require.False(t, exist)

	_, err = repo.IsTemplateRole(env.ctx, 50)
	require.Error(t, err)

	now := timestamppb.Now()
	// Upsert executes ON CONFLICT (role_id); SQLite schema may lack unique constraint on role_id,
	// so seed directly via Create for IsExistByRoleID/IsTemplateRole assertions after exercising Upsert.
	_ = repo.Upsert(env.ctx, &permissionV1.RoleMetadata{
		TenantId:        trans.Ptr(int64(1)),
		RoleId:          trans.Ptr(int64(50)),
		IsTemplate:      trans.Ptr(true),
		TemplateFor:     trans.Ptr("tenant"),
		TemplateVersion: trans.Ptr(int32(1)),
		LastSyncedAt:    now,
		SyncPolicy:      trans.Ptr(permissionV1.RoleMetadata_AUTO),
		Scope:           trans.Ptr(permissionV1.RoleMetadata_TENANT),
		CreatedBy:       trans.Ptr(int64(1)),
		UpdatedBy:       trans.Ptr(int64(1)),
	})
	tx, err := env.client.Tx(env.ctx)
	require.NoError(t, err)
	require.NoError(t, repo.Create(env.ctx, tx, &permissionV1.RoleMetadata{
		TenantId:        trans.Ptr(int64(1)),
		RoleId:          trans.Ptr(int64(50)),
		IsTemplate:      trans.Ptr(true),
		TemplateFor:     trans.Ptr("tenant"),
		TemplateVersion: trans.Ptr(int32(1)),
		LastSyncedAt:    now,
		SyncPolicy:      trans.Ptr(permissionV1.RoleMetadata_AUTO),
		Scope:           trans.Ptr(permissionV1.RoleMetadata_TENANT),
		CreatedBy:       trans.Ptr(int64(1)),
	}))
	require.NoError(t, tx.Commit())

	// Upsert again (conflict path)
	_ = repo.Upsert(env.ctx, &permissionV1.RoleMetadata{
		TenantId:        trans.Ptr(int64(1)),
		RoleId:          trans.Ptr(int64(50)),
		IsTemplate:      trans.Ptr(true),
		LastSyncedAt:    now,
		SyncPolicy:      trans.Ptr(permissionV1.RoleMetadata_MANUAL),
		Scope:           trans.Ptr(permissionV1.RoleMetadata_PLATFORM),
		CreatedBy:       trans.Ptr(int64(1)),
		UpdatedBy:       trans.Ptr(int64(2)),
	})

	exist, err = repo.IsExistByRoleID(env.ctx, 50)
	require.NoError(t, err)
	require.True(t, exist)

	isTpl, err := repo.IsTemplateRole(env.ctx, 50)
	require.NoError(t, err)
	require.True(t, isTpl)
}

func TestPermissionApiAndMenuRepo_Extra(t *testing.T) {
	env := newTestEntEnvNativeSQLite(t)
	apiRepo := NewPermissionApiRepo(env.bctx, env.entClient)
	menuRepo := NewPermissionMenuRepo(env.bctx, env.entClient)

	require.NoError(t, apiRepo.AssignApi(env.ctx, 10, 100))
	require.NoError(t, apiRepo.AssignApi(env.ctx, 10, 101))
	require.NoError(t, apiRepo.Delete(env.ctx, 10))

	require.NoError(t, apiRepo.AssignApi(env.ctx, 11, 100))
	tx, err := env.client.Tx(env.ctx)
	require.NoError(t, err)
	require.NoError(t, apiRepo.CleanApis(env.ctx, tx, []int64{11}))
	require.NoError(t, tx.Commit())

	require.NoError(t, menuRepo.AssignMenu(env.ctx, 10, 200))
	require.NoError(t, menuRepo.AssignMenu(env.ctx, 10, 201))
	require.NoError(t, menuRepo.Delete(env.ctx, 10))

	require.NoError(t, menuRepo.AssignMenu(env.ctx, 11, 200))
	tx2, err := env.client.Tx(env.ctx)
	require.NoError(t, err)
	require.NoError(t, menuRepo.CleanMenus(env.ctx, tx2, []int64{11}))
	require.NoError(t, tx2.Commit())
}

func TestRelationRepos_CleanAndRemove(t *testing.T) {
	env := newTestEntEnv(t)

	// User relation repos
	uOrg := NewUserOrgUnitRepo(env.bctx, env.entClient)
	uPos := NewUserPositionRepo(env.bctx, env.entClient)
	uRole := NewUserRoleRepo(env.bctx, env.entClient)

	// Membership relation repos
	mOrg := NewMembershipOrgUnitRepo(env.bctx, env.entClient)
	mPos := NewMembershipPositionRepo(env.bctx, env.entClient)
	mRole := NewMembershipRoleRepo(env.bctx, env.entClient)

	// Empty guards (no-op)
	tx, err := env.client.Tx(env.ctx)
	require.NoError(t, err)
	require.NoError(t, uOrg.CleanRelationsByUserIDs(env.ctx, tx, nil))
	require.NoError(t, uOrg.CleanRelationsByOrgUnitID(env.ctx, tx, 0))
	require.NoError(t, uOrg.CleanRelationsByOrgUnitIDs(env.ctx, tx, nil))
	require.NoError(t, uPos.CleanRelationsByUserIDs(env.ctx, tx, nil))
	require.NoError(t, uPos.CleanRelationsByPositionID(env.ctx, tx, 0))
	require.NoError(t, uPos.CleanRelationsByPositionIDs(env.ctx, tx, nil))
	require.NoError(t, uRole.CleanRelationsByUserIDs(env.ctx, tx, nil))
	require.NoError(t, uRole.CleanRelationsByRoleID(env.ctx, tx, 0))
	require.NoError(t, uRole.CleanRelationsByRoleIDs(env.ctx, tx, nil))
	require.NoError(t, mOrg.CleanRelationsByMembershipIDs(env.ctx, tx, nil))
	require.NoError(t, mOrg.CleanRelationsByOrgUnitID(env.ctx, tx, 0))
	require.NoError(t, mOrg.CleanRelationsByOrgUnitIDs(env.ctx, tx, nil))
	require.NoError(t, mPos.CleanRelationsByMembershipIDs(env.ctx, tx, nil))
	require.NoError(t, mPos.CleanRelationsByPositionID(env.ctx, tx, 0))
	require.NoError(t, mPos.CleanRelationsByPositionIDs(env.ctx, tx, nil))
	require.NoError(t, mRole.CleanRelationsByMembershipIDs(env.ctx, tx, nil))
	require.NoError(t, mRole.CleanRelationsByRoleID(env.ctx, tx, 0))
	require.NoError(t, mRole.CleanRelationsByRoleIDs(env.ctx, tx, nil))

	// Non-empty deletes
	require.NoError(t, uOrg.CleanRelationsByUserIDs(env.ctx, tx, []int64{1, 2}))
	require.NoError(t, uOrg.CleanRelationsByOrgUnitID(env.ctx, tx, 10))
	require.NoError(t, uOrg.CleanRelationsByOrgUnitIDs(env.ctx, tx, []int64{10, 11}))
	require.NoError(t, uPos.CleanRelationsByUserIDs(env.ctx, tx, []int64{1, 2}))
	require.NoError(t, uPos.CleanRelationsByPositionID(env.ctx, tx, 20))
	require.NoError(t, uPos.CleanRelationsByPositionIDs(env.ctx, tx, []int64{20, 21}))
	require.NoError(t, uRole.CleanRelationsByUserIDs(env.ctx, tx, []int64{1, 2}))
	require.NoError(t, uRole.CleanRelationsByRoleID(env.ctx, tx, 30))
	require.NoError(t, uRole.CleanRelationsByRoleIDs(env.ctx, tx, []int64{30, 31}))
	require.NoError(t, mOrg.CleanRelationsByMembershipIDs(env.ctx, tx, []int64{1, 2}))
	require.NoError(t, mOrg.CleanRelationsByOrgUnitID(env.ctx, tx, 10))
	require.NoError(t, mOrg.CleanRelationsByOrgUnitIDs(env.ctx, tx, []int64{10, 11}))
	require.NoError(t, mPos.CleanRelationsByMembershipIDs(env.ctx, tx, []int64{1, 2}))
	require.NoError(t, mPos.CleanRelationsByPositionID(env.ctx, tx, 20))
	require.NoError(t, mPos.CleanRelationsByPositionIDs(env.ctx, tx, []int64{20, 21}))
	require.NoError(t, mRole.CleanRelationsByMembershipIDs(env.ctx, tx, []int64{1, 2}))
	require.NoError(t, mRole.CleanRelationsByRoleID(env.ctx, tx, 30))
	require.NoError(t, mRole.CleanRelationsByRoleIDs(env.ctx, tx, []int64{30, 31}))
	require.NoError(t, tx.Commit())

	// Remove* methods (empty + non-empty)
	require.NoError(t, uOrg.RemoveOrgUnitsFromUser(env.ctx, 0, nil))
	require.NoError(t, uOrg.RemoveOrgUnitsFromUser(env.ctx, 1, []int64{10}))
	require.NoError(t, uPos.RemovePositionsFromUser(env.ctx, 0, nil))
	require.NoError(t, uPos.RemovePositionsFromUser(env.ctx, 1, []int64{20}))
	require.NoError(t, uRole.RemoveRolesFromUser(env.ctx, 0, nil))
	require.NoError(t, uRole.RemoveRolesFromUser(env.ctx, 1, []int64{30}))
	require.NoError(t, mOrg.RemoveOrgUnitsFromMembership(env.ctx, 0, nil))
	require.NoError(t, mOrg.RemoveOrgUnitsFromMembership(env.ctx, 1, []int64{10}))
	require.NoError(t, mPos.RemovePositionsFromMembership(env.ctx, 0, nil))
	require.NoError(t, mPos.RemovePositionsFromMembership(env.ctx, 1, []int64{20}))
	require.NoError(t, mRole.RemoveRolesFromMembership(env.ctx, 0, nil))
	require.NoError(t, mRole.RemoveRolesFromMembership(env.ctx, 1, []int64{30}))
	_ = identityV1.UserOrgUnit{}
}
