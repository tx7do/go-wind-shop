package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
)

func TestResolveSearchEngine(t *testing.T) {
	t.Run("explicit env var overrides config", func(t *testing.T) {
		dataCfg := &conf.Data{
			Opensearch: &conf.Data_OpenSearch{},
		}
		engine, err := resolveSearchEngine(dataCfg, " MeiliSearch ")
		require.NoError(t, err)
		assert.Equal(t, SearchEngineMeilisearch, engine)

		engine, err = resolveSearchEngine(dataCfg, "typesense")
		require.NoError(t, err)
		assert.Equal(t, SearchEngineTypesense, engine)

		engine, err = resolveSearchEngine(dataCfg, "OPENSEARCH")
		require.NoError(t, err)
		assert.Equal(t, SearchEngineOpenSearch, engine)
	})

	t.Run("invalid env var returns error", func(t *testing.T) {
		_, err := resolveSearchEngine(&conf.Data{}, "algolia")
		require.Error(t, err)
	})

	t.Run("auto detect priority", func(t *testing.T) {
		engine, err := resolveSearchEngine(&conf.Data{
			Opensearch:  &conf.Data_OpenSearch{},
			Meilisearch: &conf.Data_Meilisearch{},
			Typesense:   &conf.Data_Typesense{},
		}, "")
		require.NoError(t, err)
		assert.Equal(t, SearchEngineMeilisearch, engine)

		engine, err = resolveSearchEngine(&conf.Data{
			Opensearch: &conf.Data_OpenSearch{},
			Typesense:  &conf.Data_Typesense{},
		}, "")
		require.NoError(t, err)
		assert.Equal(t, SearchEngineOpenSearch, engine)

		engine, err = resolveSearchEngine(&conf.Data{
			Typesense: &conf.Data_Typesense{},
		}, "")
		require.NoError(t, err)
		assert.Equal(t, SearchEngineTypesense, engine)
	})

	t.Run("no config returns error", func(t *testing.T) {
		_, err := resolveSearchEngine(&conf.Data{}, "")
		require.Error(t, err)

		_, err = resolveSearchEngine(nil, "")
		require.Error(t, err)
	})
}

func TestSearchHelpers(t *testing.T) {
	assert.Equal(t, "101_zh-CN", productDocID("101", "zh-CN"))

	page, pageSize := normalizeSearchPagination(-1, 0)
	assert.Equal(t, 0, page)
	assert.Equal(t, 20, pageSize)

	page, pageSize = normalizeSearchPagination(2, 999)
	assert.Equal(t, 2, page)
	assert.Equal(t, maxProductSearchPageSize, pageSize)

	assert.Equal(t, 8, normalizeSuggestSize(0))
	assert.Equal(t, 20, normalizeSuggestSize(50))
	assert.Equal(t, 12, normalizeSuggestSize(12))
}

func TestSearchFilters(t *testing.T) {
	assert.Equal(t, `status = "PRODUCT_STATUS_ACTIVE" AND language = "zh-CN"`,
		buildMeilisearchFilter("PRODUCT_STATUS_ACTIVE", "zh-CN"))
	assert.Equal(t, `status = "a\"b\\c" AND language = "en-US"`,
		buildMeilisearchFilter(`a"b\c`, "en-US"))

	assert.Equal(t, "status:=`PRODUCT_STATUS_ACTIVE` && language:=`zh-CN`",
		buildTypesenseFilter("PRODUCT_STATUS_ACTIVE", "zh-CN"))
	assert.Equal(t, "status:=`a\\`b` && language:=`en-US`",
		buildTypesenseFilter("a`b", "en-US"))
}

func TestProductSearchRepoNilBackendGuards(t *testing.T) {
	ctx := context.Background()
	repo := &ProductSearchRepo{}

	assert.Equal(t, "", repo.Engine())
	assert.Error(t, repo.EnsureIndexTemplate(ctx))
	assert.Error(t, repo.IndexProduct(ctx, &ProductDocument{ProductID: "1", Language: "zh-CN"}))
	assert.Error(t, repo.DeleteProduct(ctx, 1, []string{"zh-CN"}))
	_, err := repo.IndexExists(ctx)
	assert.Error(t, err)
	_, err = repo.SearchProducts(ctx, "phone", "zh-CN", "PRODUCT_STATUS_ACTIVE", 0, 10)
	assert.Error(t, err)
	_, err = repo.ListAllProductDocRefs(ctx)
	assert.Error(t, err)
	_, err = repo.SuggestProductNames(ctx, "ph", "zh-CN", "PRODUCT_STATUS_ACTIVE", 5)
	assert.Error(t, err)
}
