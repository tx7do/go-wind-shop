package data

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
)

func TestSearchBackends_ErrorAndEdgeBranches(t *testing.T) {
	ctx := context.Background()
	logger := bLogger.NewStdLogger()

	doc := &ProductDocument{
		ProductID:        "202",
		Language:         "zh-CN",
		Status:           "PRODUCT_STATUS_ACTIVE",
		Name:             "Test Item",
		ShortDescription: "Short",
	}

	// 1. Meilisearch: 500 error branches + 404 index-not-found create path
	msMode := "err500"
	msSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch msMode {
		case "err500":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"message":"boom","code":"internal"}`))
		case "notfound":
			if r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/indexes/products") && !strings.Contains(r.URL.Path, "/documents") {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"message":"index not found","code":"index_not_found"}`))
				return
			}
			if r.Method == http.MethodPost && r.URL.Path == "/indexes" {
				w.WriteHeader(http.StatusAccepted)
				_, _ = w.Write([]byte(`{"taskUid":2,"indexUid":"products","status":"enqueued"}`))
				return
			}
			if strings.Contains(r.URL.Path, "/tasks/") {
				_, _ = w.Write([]byte(`{"uid":2,"status":"succeeded"}`))
				return
			}
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"taskUid":2,"status":"enqueued"}`))
		case "multi":
			if strings.Contains(r.URL.Path, "/documents/fetch") || (strings.Contains(r.URL.Path, "/documents") && r.Method == http.MethodGet) {
				_, _ = w.Write([]byte(`{"results":[{"id":"202_zh-CN","product_id":"202","language":"zh-CN"},{"id":"bad","product_id":"","language":""}],"total":2,"offset":0,"limit":1000}`))
				return
			}
			if strings.Contains(r.URL.Path, "/search") {
				_, _ = w.Write([]byte(`{"hits":[{"id":"202_zh-CN","product_id":"202","language":"zh-CN","name":"Item A"},{"id":"203_zh-CN","product_id":"203","language":"zh-CN","name":"Item A"}],"estimatedTotalHits":2}`))
				return
			}
			_, _ = w.Write([]byte(`{"uid":"products"}`))
		}
	}))
	defer msSrv.Close()

	msCfg := &conf.Bootstrap{
		Data: &conf.Data{
			Meilisearch: &conf.Data_Meilisearch{
				Host:   trans.Ptr(msSrv.URL),
				ApiKey: trans.Ptr("k"),
			},
		},
	}
	t.Setenv("SEARCH_ENGINE", SearchEngineMeilisearch)
	msB, msCleanup, err := NewProductSearchBackend(bootstrap.NewContextWithParam(ctx, nil, msCfg, logger))
	require.NoError(t, err)
	require.NotNil(t, msB)
	defer msCleanup()

	assert.Error(t, msB.EnsureIndex(ctx))
	assert.Error(t, msB.IndexProduct(ctx, doc))
	assert.Error(t, msB.DeleteProduct(ctx, 202, []string{"zh-CN"}))
	_, err = msB.IndexExists(ctx)
	assert.Error(t, err)
	_, err = msB.SearchProducts(ctx, "item", "PRODUCT_STATUS_ACTIVE", "zh-CN", -1, 0)
	assert.Error(t, err)
	_, err = msB.ListAllProductDocRefs(ctx)
	assert.Error(t, err)
	_, err = msB.SuggestProductNames(ctx, "it", "PRODUCT_STATUS_ACTIVE", "zh-CN", 0)
	assert.Error(t, err)

	msMode = "notfound"
	exists, err := msB.IndexExists(ctx)
	require.NoError(t, err)
	assert.False(t, exists)
	_ = msB.EnsureIndex(ctx)

	msMode = "multi"
	refs, err := msB.ListAllProductDocRefs(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, refs)
	sugs, err := msB.SuggestProductNames(ctx, "it", "PRODUCT_STATUS_ACTIVE", "zh-CN", 5)
	require.NoError(t, err)
	assert.NotEmpty(t, sugs)
	res, err := msB.SearchProducts(ctx, "it", "PRODUCT_STATUS_ACTIVE", "zh-CN", 0, 10)
	require.NoError(t, err)
	assert.NotEmpty(t, res.Hits)

	// Nil doc guard
	assert.Error(t, msB.IndexProduct(ctx, nil))
	// Empty languages guard
	assert.NoError(t, msB.DeleteProduct(ctx, 202, nil))
	// Empty query suggestion guard
	_, err = msB.SuggestProductNames(ctx, "   ", "PRODUCT_STATUS_ACTIVE", "zh-CN", 5)
	require.NoError(t, err)

	// 2. Typesense: 500 error branches + 404 index-not-found + empty guards
	tsMode := "err500"
	tsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch tsMode {
		case "err500":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"message":"boom"}`))
		case "notfound":
			if r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/collections/products") {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"message":"Not Found"}`))
				return
			}
			_, _ = w.Write([]byte(`{"name":"products"}`))
		}
	}))
	defer tsSrv.Close()

	tsCfg := &conf.Bootstrap{
		Data: &conf.Data{
			Typesense: &conf.Data_Typesense{
				Nodes:  []string{tsSrv.URL},
				ApiKey: trans.Ptr("k"),
			},
		},
	}
	t.Setenv("SEARCH_ENGINE", SearchEngineTypesense)
	tsB, tsCleanup, err := NewProductSearchBackend(bootstrap.NewContextWithParam(ctx, nil, tsCfg, logger))
	require.NoError(t, err)
	require.NotNil(t, tsB)
	defer tsCleanup()

	assert.Error(t, tsB.EnsureIndex(ctx))
	assert.Error(t, tsB.IndexProduct(ctx, doc))
	_ = tsB.DeleteProduct(ctx, 202, []string{"zh-CN"})
	_, err = tsB.IndexExists(ctx)
	assert.Error(t, err)
	_, err = tsB.SearchProducts(ctx, "item", "PRODUCT_STATUS_ACTIVE", "zh-CN", -1, 0)
	assert.Error(t, err)
	_, err = tsB.ListAllProductDocRefs(ctx)
	assert.Error(t, err)
	_, err = tsB.SuggestProductNames(ctx, "it", "PRODUCT_STATUS_ACTIVE", "zh-CN", 0)
	assert.Error(t, err)

	tsMode = "notfound"
	exists, err = tsB.IndexExists(ctx)
	require.NoError(t, err)
	assert.False(t, exists)
	_ = tsB.EnsureIndex(ctx)
	assert.Error(t, tsB.IndexProduct(ctx, nil))
	assert.NoError(t, tsB.DeleteProduct(ctx, 202, nil))
	_, _ = tsB.SuggestProductNames(ctx, "   ", "PRODUCT_STATUS_ACTIVE", "zh-CN", 5)
}
