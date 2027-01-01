package data

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	"go-wind-shop/app/core/service/internal/data/ent/stockalert"
	"go-wind-shop/app/core/service/internal/data/ent/usermfafactor"
)

func TestSearchBackends_WithHTTPStub(t *testing.T) {
	ctx := context.Background()
	logger := bLogger.NewStdLogger()

	doc := &ProductDocument{
		ProductID:        "101",
		Language:         "en-US",
		Status:           "PRODUCT_STATUS_ACTIVE",
		Name:             "Running Shoe",
		ShortDescription: "Light",
		LongDescription:  "Very comfortable",
		ImageURL:         "https://example.com/shoe.png",
	}

	exercise := func(b ProductSearchBackend) {
		_ = b.EnsureIndex(ctx)
		_ = b.IndexProduct(ctx, doc)
		_ = b.DeleteProduct(ctx, 101, []string{"en-US"})
		_, _ = b.IndexExists(ctx)
		_, _ = b.SearchProducts(ctx, "shoe", "PRODUCT_STATUS_ACTIVE", "en-US", 0, 10)
		_, _ = b.ListAllProductDocRefs(ctx)
		_, _ = b.SuggestProductNames(ctx, "sh", "PRODUCT_STATUS_ACTIVE", "en-US", 5)
	}

	// Nil config guard
	nilBctx := bootstrap.NewContextWithParam(ctx, nil, nil, logger)
	bNil, cleanupNil, err := NewProductSearchBackend(nilBctx)
	require.NoError(t, err)
	require.Nil(t, bNil)
	cleanupNil()

	// OpenSearch stub server
	osSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(r.URL.Path, "_search"):
			_, _ = w.Write([]byte(`{"hits":{"total":{"value":1},"hits":[{"_id":"101_en-US","_source":{"product_id":"101","language":"en-US","status":"PRODUCT_STATUS_ACTIVE","name":"Running Shoe"}}]},"aggregations":{}}`))
		case r.Method == http.MethodHead:
			w.WriteHeader(http.StatusOK)
		default:
			_, _ = w.Write([]byte(`{"acknowledged":true,"result":"created"}`))
		}
	}))
	defer osSrv.Close()

	osCfg := &conf.Bootstrap{
		Data: &conf.Data{
			Opensearch: &conf.Data_OpenSearch{
				Addresses: []string{osSrv.URL},
			},
		},
	}
	t.Setenv("SEARCH_ENGINE", SearchEngineOpenSearch)
	osBctx := bootstrap.NewContextWithParam(ctx, nil, osCfg, logger)
	osBackend, osCleanup, err := NewProductSearchBackend(osBctx)
	if err == nil && osBackend != nil {
		defer osCleanup()
		exercise(osBackend)
	}

	// Meilisearch stub server
	msSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(r.URL.Path, "/search"):
			_, _ = w.Write([]byte(`{"hits":[{"id":"101_en-US","product_id":"101","language":"en-US","status":"PRODUCT_STATUS_ACTIVE","name":"Running Shoe"}],"estimatedTotalHits":1}`))
		case strings.Contains(r.URL.Path, "/documents") && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"results":[{"id":"101_en-US","product_id":"101","language":"en-US"}],"total":1,"offset":0,"limit":1000}`))
		case strings.Contains(r.URL.Path, "/tasks/"):
			_, _ = w.Write([]byte(`{"uid":1,"status":"succeeded"}`))
		case r.Method == http.MethodPut || (r.Method == http.MethodPost && !strings.Contains(r.URL.Path, "/search")):
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"taskUid":1,"indexUid":"products","status":"enqueued"}`))
		default:
			_, _ = w.Write([]byte(`{"uid":"products","taskUid":1,"status":"enqueued"}`))
		}
	}))
	defer msSrv.Close()

	msCfg := &conf.Bootstrap{
		Data: &conf.Data{
			Meilisearch: &conf.Data_Meilisearch{
				Host:   trans.Ptr(msSrv.URL),
				ApiKey: trans.Ptr("test-key"),
			},
		},
	}
	t.Setenv("SEARCH_ENGINE", SearchEngineMeilisearch)
	msBctx := bootstrap.NewContextWithParam(ctx, nil, msCfg, logger)
	msBackend, msCleanup, err := NewProductSearchBackend(msBctx)
	if err == nil && msBackend != nil {
		defer msCleanup()
		exercise(msBackend)
	}

	// Typesense stub server
	tsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(r.URL.Path, "/documents/search"):
			_, _ = w.Write([]byte(`{"found":1,"hits":[{"document":{"id":"101_en-US","product_id":"101","language":"en-US","status":"PRODUCT_STATUS_ACTIVE","name":"Running Shoe"}}]}`))
		case strings.Contains(r.URL.Path, "/documents/export"):
			_, _ = w.Write([]byte("{\"id\":\"101_en-US\",\"product_id\":\"101\",\"language\":\"en-US\"}\n"))
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/collections/products"):
			_, _ = w.Write([]byte(`{"name":"products","num_documents":1}`))
		default:
			_, _ = w.Write([]byte(`{"name":"products","id":"101_en-US"}`))
		}
	}))
	defer tsSrv.Close()

	tsCfg := &conf.Bootstrap{
		Data: &conf.Data{
			Typesense: &conf.Data_Typesense{
				Nodes:  []string{tsSrv.URL},
				ApiKey: trans.Ptr("test-key"),
			},
		},
	}
	t.Setenv("SEARCH_ENGINE", SearchEngineTypesense)
	tsBctx := bootstrap.NewContextWithParam(ctx, nil, tsCfg, logger)
	tsBackend, tsCleanup, err := NewProductSearchBackend(tsBctx)
	if err == nil && tsBackend != nil {
		defer tsCleanup()
		exercise(tsBackend)
	}
}

func TestStockAlertAndUserMfaHelpers(t *testing.T) {
	env := newTestEntEnv(t)

	// StockAlertRepo
	saRepo := NewStockAlertRepo(env.bctx, env.entClient)
	_, err := env.client.StockAlert.Create().
		SetSkuID(10).
		SetThreshold(5).
		SetStatus(stockalert.StatusStockAlertStatusOpen).
		Save(env.ctx)
	require.NoError(t, err)

	_, err = saRepo.List(env.ctx, nil)
	require.Error(t, err)

	_, err = saRepo.List(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)

	admins, err := saRepo.ListAdminUserIDs(env.ctx)
	require.NoError(t, err)
	require.Empty(t, admins)

	// UserMfaFactorRepo FindFirstByUser
	mfaRepo := NewUserMfaFactorRepo(env.bctx, env.entClient)
	_, _, found, err := mfaRepo.FindFirstByUser(env.ctx, 999, usermfafactor.MethodTotp)
	require.NoError(t, err)
	require.False(t, found)
}
