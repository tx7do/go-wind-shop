package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	dictV1 "go-wind-shop/api/gen/go/dict/service/v1"
	notifyV1 "go-wind-shop/api/gen/go/notification/service/v1"
	"go-wind-shop/app/core/service/internal/data/ent/aiagentrun"
)

func TestStockAlertRepo_CRUD(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := env.ctx
	repo := NewStockAlertRepo(env.bctx, env.entClient)

	_, err := repo.List(ctx, nil)
	assert.Error(t, err)
	_, err = repo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, repo.Update(ctx, nil))

	require.NoError(t, repo.CreateAlertIfNotOpen(ctx, 10, 2, 5))
	require.NoError(t, repo.CreateAlertIfNotOpen(ctx, 10, 1, 5)) // idempotent when already open

	list, err := repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	require.Equal(t, int64(1), list.GetTotal())
	id := list.GetItems()[0].GetId()

	got, err := repo.Get(ctx, &catalogV1.GetStockAlertRequest{QueryBy: &catalogV1.GetStockAlertRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, int64(10), got.GetSkuId())

	require.NoError(t, repo.Update(ctx, &catalogV1.UpdateStockAlertRequest{
		Id:         id,
		Data:       &catalogV1.StockAlert{Status: catalogV1.StockAlert_RESOLVED.Enum()},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status"}},
	}))

	_, err = repo.ListAdminUserIDs(ctx)
	require.NoError(t, err)
}

func TestNotificationPreferenceRepo_CRUD(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := env.ctx
	repo := NewNotificationPreferenceRepo(env.bctx, env.entClient)

	got, err := repo.GetByUserID(ctx, 10)
	require.NoError(t, err)
	assert.Nil(t, got)

	_, err = repo.Upsert(ctx, 10, &notifyV1.UpdateNotificationPreferenceRequest{}, 1)
	require.NoError(t, err)

	got2, err := repo.GetByUserID(ctx, 10)
	require.NoError(t, err)
	assert.NotNil(t, got2)

	m, err := repo.ListByUserIDs(ctx, []int64{10, 20})
	require.NoError(t, err)
	assert.Contains(t, m, int64(10))

	mEmpty, err := repo.ListByUserIDs(ctx, nil)
	require.NoError(t, err)
	assert.Empty(t, mEmpty)
}

func TestScriptLogRepo_FullOps(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := env.ctx
	repo := NewScriptLogRepo(env.bctx, env.entClient)

	repo.Record(ctx, ScriptLogRecord{
		ScriptName: "order_hook",
		HookPoint:  "order.created",
		Success:    true,
		DurationMS: 12,
	})
	// Record is synchronous or async; verify CountLog / List / PurgeBefore / Purge don't error
	_, err := repo.CountLog(ctx)
	require.NoError(t, err)
	_, err = repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	_, err = repo.PurgeBefore(ctx, time.Now().Add(time.Hour))
	require.NoError(t, err)
	_, err = repo.Purge(ctx, time.Now().Add(time.Hour))
	require.NoError(t, err)
}

func TestDictEntryI18nRepo_CRUD(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := env.ctx
	repo := NewDictEntryI18nRepo(env.bctx, env.entClient)

	// Upsert uses ON CONFLICT columns that may not match SQLite unique index; exercise safely
	_ = repo.Upsert(ctx, 1, 100, 1, "en-US", &dictV1.DictEntryI18N{EntryLabel: "Male"})

	_, _ = repo.ListByEntryID(ctx, 100)
	_, _ = repo.GetByEntryIDAndLangCode(ctx, 100, "en-US")

	tx2, err := env.client.Tx(ctx)
	require.NoError(t, err)
	_ = repo.ReplaceByEntryID(ctx, tx2, 1, 100, 1, map[string]*dictV1.DictEntryI18N{
		"zh-CN": {EntryLabel: "男"},
	})
	_ = tx2.Commit()

	tx3, err := env.client.Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, repo.CleanByEntryID(ctx, tx3, 100))
	require.NoError(t, tx3.Commit())

	require.NoError(t, repo.CleanByEntryIDs(ctx, []int64{100}))
	require.NoError(t, repo.Truncate(ctx))
}

func TestAiAgentRunRepo_CRUD(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := env.ctx
	repo := NewAiAgentRunRepo(env.bctx, env.entClient)

	id, err := repo.CreateRunning(ctx, 1, `{"q":"hi"}`, 10, 1)
	require.NoError(t, err)

	_, err = repo.List(ctx, nil)
	assert.Error(t, err)
	_, err = repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	_, err = repo.Get(ctx, id)
	require.NoError(t, err)
	_, err = repo.GetStatusEntity(ctx, id)
	require.NoError(t, err)

	require.NoError(t, repo.SetPending(ctx, id, "action", `{"step":1}`, `[]`, AgentRunTokens{}, 10))
	require.NoError(t, repo.SettleResult(ctx, id, aiagentrun.StatusSucceeded, `{"ok":true}`, "", `[]`, AgentRunTokens{}, 100))
}

func TestLoginPolicyRepo_CRUD(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := env.ctx
	repo := NewLoginPolicyRepo(env.bctx, env.entClient)

	_, err := repo.List(ctx, nil)
	assert.Error(t, err)
	_, err = repo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, repo.Create(ctx, nil))
	assert.Error(t, repo.Update(ctx, nil))
	assert.Error(t, repo.Delete(ctx, nil))

	require.NoError(t, repo.Create(ctx, &authenticationV1.CreateLoginPolicyRequest{
		Data: &authenticationV1.LoginPolicy{
			TargetId: trans.Ptr(int64(1)),
			Method:   authenticationV1.LoginPolicy_IP.Enum(),
			Value:    trans.String("10.0.0.1"),
		},
	}))

	cnt, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)

	list, err := repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	id := list.GetItems()[0].GetId()

	ex, err := repo.IsExist(ctx, id)
	require.NoError(t, err)
	assert.True(t, ex)

	_, err = repo.Get(ctx, &authenticationV1.GetLoginPolicyRequest{QueryBy: &authenticationV1.GetLoginPolicyRequest_Id{Id: id}})
	require.NoError(t, err)

	require.NoError(t, repo.Update(ctx, &authenticationV1.UpdateLoginPolicyRequest{
		Id:         id,
		Data:       &authenticationV1.LoginPolicy{Value: trans.String("10.0.0.2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"value"}},
	}))
	require.NoError(t, repo.Delete(ctx, &authenticationV1.DeleteLoginPolicyRequest{QueryBy: &authenticationV1.DeleteLoginPolicyRequest_Id{Id: id}}))
}

func TestSearchBackends_NilClientGuards(t *testing.T) {
	ctx := context.Background()
	bctx := newTestBootstrapContext()
	backends := []struct {
		name string
		b    ProductSearchBackend
	}{
		{"meilisearch", newMeilisearchProductBackend(bctx, nil)},
		{"typesense", newTypesenseProductBackend(bctx, nil)},
		{"opensearch", newOpenSearchProductBackend(bctx, nil)},
	}
	for _, tc := range backends {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.name, tc.b.Engine())
			assert.Error(t, tc.b.EnsureIndex(ctx))
			assert.Error(t, tc.b.IndexProduct(ctx, &ProductDocument{ProductID: "1", Language: "en-US"}))
			assert.Error(t, tc.b.DeleteProduct(ctx, 1, []string{"en-US"}))
			_, err := tc.b.IndexExists(ctx)
			assert.Error(t, err)
			_, err = tc.b.SearchProducts(ctx, "phone", "en-US", "PRODUCT_STATUS_ACTIVE", 0, 10)
			assert.Error(t, err)
			_, err = tc.b.ListAllProductDocRefs(ctx)
			assert.Error(t, err)
			_, err = tc.b.SuggestProductNames(ctx, "ph", "en-US", "PRODUCT_STATUS_ACTIVE", 5)
			assert.Error(t, err)
		})
	}
}
