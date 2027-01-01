package data

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"

	interactionV1 "go-wind-shop/api/gen/go/interaction/service/v1"
	"go-wind-shop/app/core/service/internal/data/ent/commentlike"
	"go-wind-shop/app/core/service/internal/data/ent/dicttype"
)

func TestPermissionFilterExprHelper(t *testing.T) {
	clearFilterExprByFieldNames(nil, "id")

	expr := &paginationV1.FilterExpr{
		Conditions: []*paginationV1.FilterCondition{
			{Field: "id"},
			{Field: "name"},
		},
		Groups: []*paginationV1.FilterExpr{
			{
				Conditions: []*paginationV1.FilterCondition{
					{Field: "id"},
					{Field: "code"},
				},
			},
		},
	}
	clearFilterExprByFieldNames(expr, "id")
	require.Len(t, expr.Conditions, 1)
	require.Equal(t, "name", expr.Conditions[0].Field)
	require.Len(t, expr.Groups[0].Conditions, 1)
	require.Equal(t, "code", expr.Groups[0].Conditions[0].Field)
}

func TestLoadOpenSearchCACert(t *testing.T) {
	pem, err := loadOpenSearchCACert(nil)
	require.NoError(t, err)
	require.Nil(t, pem)

	_, err = loadOpenSearchCACert(&conf.TLS{File: &conf.TLS_File{}})
	require.Error(t, err)

	_, err = loadOpenSearchCACert(&conf.TLS{})
	require.Error(t, err)

	raw := []byte("-----BEGIN CERTIFICATE-----\nTEST\n-----END CERTIFICATE-----\n")
	pem, err = loadOpenSearchCACert(&conf.TLS{Config: &conf.TLS_Config{CaPem: raw}})
	require.NoError(t, err)
	require.Equal(t, raw, pem)
}

func TestNewProductSearchRepo_AndBackendGuards(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewProductSearchRepo(env.bctx, nil)
	require.NotNil(t, repo)
	require.Equal(t, "", repo.Engine())

	// Ensure nil client guards on all 3 backends
	ms := newMeilisearchProductBackend(env.bctx, nil)
	require.Equal(t, SearchEngineMeilisearch, ms.Engine())
	require.Error(t, ms.EnsureIndex(env.ctx))
	require.Error(t, ms.IndexProduct(env.ctx, nil))
	require.Error(t, ms.DeleteProduct(env.ctx, 1, []string{"en"}))
	_, err := ms.IndexExists(env.ctx)
	require.Error(t, err)
	_, err = ms.SearchProducts(env.ctx, "q", "ACTIVE", "en", 0, 10)
	require.Error(t, err)
	_, err = ms.ListAllProductDocRefs(env.ctx)
	require.Error(t, err)
	_, err = ms.SuggestProductNames(env.ctx, "q", "ACTIVE", "en", 5)
	require.Error(t, err)

	ts := newTypesenseProductBackend(env.bctx, nil)
	require.Equal(t, SearchEngineTypesense, ts.Engine())
	require.Error(t, ts.EnsureIndex(env.ctx))
	require.Error(t, ts.IndexProduct(env.ctx, nil))
	require.Error(t, ts.DeleteProduct(env.ctx, 1, []string{"en"}))
	_, err = ts.IndexExists(env.ctx)
	require.Error(t, err)
	_, err = ts.SearchProducts(env.ctx, "q", "ACTIVE", "en", 0, 10)
	require.Error(t, err)
	_, err = ts.ListAllProductDocRefs(env.ctx)
	require.Error(t, err)
	_, err = ts.SuggestProductNames(env.ctx, "q", "ACTIVE", "en", 5)
	require.Error(t, err)

	osb := newOpenSearchProductBackend(env.bctx, nil)
	require.Equal(t, SearchEngineOpenSearch, osb.Engine())
	require.Error(t, osb.EnsureIndex(env.ctx))
	require.Error(t, osb.IndexProduct(env.ctx, nil))
	require.Error(t, osb.DeleteProduct(env.ctx, 1, []string{"en"}))
	_, err = osb.IndexExists(env.ctx)
	require.Error(t, err)
	_, err = osb.SearchProducts(env.ctx, "q", "ACTIVE", "en", 0, 10)
	require.Error(t, err)
	_, err = osb.ListAllProductDocRefs(env.ctx)
	require.Error(t, err)
	_, err = osb.SuggestProductNames(env.ctx, "q", "ACTIVE", "en", 5)
	require.Error(t, err)
}

func TestInteractionRepo_LedgerAndCounterHelpers(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewInteractionRepo(env.bctx, env.entClient)

	tx, err := env.client.Tx(env.ctx)
	require.NoError(t, err)

	// Invalid metric & target type
	_, err = repo.deleteLedgerRow(env.ctx, tx, 1, 10, 20, interactionV1.TargetType_TARGET_TYPE_COMMENT, interactionV1.CounterMetric_COUNTER_METRIC_UNSPECIFIED)
	require.Error(t, err)
	_, err = repo.deleteLedgerRow(env.ctx, tx, 1, 10, 20, interactionV1.TargetType_TARGET_TYPE_UNSPECIFIED, interactionV1.CounterMetric_COUNTER_METRIC_LIKE)
	require.Error(t, err)

	// Seed a comment_like row then delete it via deleteLedgerRow
	_, err = tx.CommentLike.Create().
		SetTenantID(1).
		SetUserID(10).
		SetCommentID(20).
		Save(env.ctx)
	require.NoError(t, err)
	affected, err := repo.deleteLedgerRow(env.ctx, tx, 1, 10, 20, interactionV1.TargetType_TARGET_TYPE_COMMENT, interactionV1.CounterMetric_COUNTER_METRIC_LIKE)
	require.NoError(t, err)
	require.Equal(t, 1, affected)

	cntLeft, err := tx.CommentLike.Query().Where(commentlike.CommentIDEQ(20)).Count(env.ctx)
	require.NoError(t, err)
	require.Equal(t, 0, cntLeft)

	// adjustCounterRow: negative delta on missing row is no-op
	require.NoError(t, repo.adjustCounterRow(env.ctx, tx, 1, 99, interactionV1.TargetType_TARGET_TYPE_COMMENT, interactionV1.CounterMetric_COUNTER_METRIC_LIKE, -1))
	// Positive delta creates row
	require.NoError(t, repo.adjustCounterRow(env.ctx, tx, 1, 99, interactionV1.TargetType_TARGET_TYPE_COMMENT, interactionV1.CounterMetric_COUNTER_METRIC_LIKE, 2))
	// Increment existing
	require.NoError(t, repo.adjustCounterRow(env.ctx, tx, 1, 99, interactionV1.TargetType_TARGET_TYPE_COMMENT, interactionV1.CounterMetric_COUNTER_METRIC_LIKE, 1))
	// Decrement to 0 deletes row
	require.NoError(t, repo.adjustCounterRow(env.ctx, tx, 1, 99, interactionV1.TargetType_TARGET_TYPE_COMMENT, interactionV1.CounterMetric_COUNTER_METRIC_LIKE, -3))

	require.NoError(t, tx.Commit())
}

func TestUserRepo_RelationQueryOneToMany(t *testing.T) {
	env := newTestEntEnv(t)
	mrRepo := NewMembershipRoleRepo(env.bctx, env.entClient)
	moRepo := NewMembershipOrgUnitRepo(env.bctx, env.entClient)
	mpRepo := NewMembershipPositionRepo(env.bctx, env.entClient)
	mRepo := NewMembershipRepo(env.bctx, env.entClient, mrRepo, mpRepo, moRepo)
	uRepo := NewUserRepo(env.bctx, env.entClient, nil, nil, nil, mRepo).(*userRepo)

	// Empty inputs
	ids, err := uRepo.queryUserIDsByRelationIDsUserTenantRelationOneToMany(env.ctx, nil, nil, nil)
	require.NoError(t, err)
	require.Nil(t, ids)

	// Non-empty inputs (no matches)
	ids, err = uRepo.queryUserIDsByRelationIDsUserTenantRelationOneToMany(env.ctx, []int64{1}, []int64{2}, []int64{3})
	require.NoError(t, err)
	require.Empty(t, ids)
}

func TestBrandAndCategory_FilterByTranslationName(t *testing.T) {
	env := newTestEntEnv(t)
	bTr := NewBrandTranslationRepo(env.bctx, env.entClient)
	bRepo := NewBrandRepo(env.bctx, env.entClient, bTr)
	cTr := NewCategoryTranslationRepo(env.bctx, env.entClient)
	cRepo := NewCategoryRepo(env.bctx, env.entClient, cTr)

	_, err := bRepo.filterByTranslationName(env.ctx, env.client.Brand.Query(), "nike", false)
	require.NoError(t, err)

	_, err = cRepo.filterByTranslationName(env.ctx, env.client.Category.Query(), "shoes", false)
	require.NoError(t, err)

	// DictEntryRepo CleanByTypeID with entry + i18n
	i18nRepo := NewDictEntryI18nRepo(env.bctx, env.entClient)
	entryRepo := NewDictEntryRepo(env.bctx, env.entClient, i18nRepo)
	tx, err := env.client.Tx(env.ctx)
	require.NoError(t, err)
	require.Error(t, entryRepo.CleanByTypeID(env.ctx, tx, 0))
	dt, err := tx.DictType.Create().SetTypeCode("clean_me").SetTypeName("Clean Me").Save(env.ctx)
	require.NoError(t, err)
	entry, err := tx.DictEntry.Create().SetDictType(dt).SetEntryValue("v1").Save(env.ctx)
	require.NoError(t, err)
	_, err = tx.DictEntryI18n.Create().SetDictEntry(entry).SetLanguageCode("en").SetEntryLabel("Label").Save(env.ctx)
	require.NoError(t, err)
	require.NoError(t, entryRepo.CleanByTypeID(env.ctx, tx, dt.ID))
	left, err := tx.DictType.Query().Where(dicttype.IDEQ(dt.ID)).Count(env.ctx)
	require.NoError(t, err)
	require.Equal(t, 1, left)
	require.NoError(t, tx.Commit())
}

func TestUserTokenCache_Get(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	cache := NewUserTokenCache(newTestBootstrapContext(), rdb)
	ctx := context.Background()

	require.Empty(t, cache.get(ctx, "missing_key"))

	require.NoError(t, rdb.Set(ctx, "present_key", "tok_val", 0).Err())
	require.Equal(t, "tok_val", cache.get(ctx, "present_key"))
}
