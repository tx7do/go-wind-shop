package service

import (
	"database/sql/driver"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/trans"

	aiV1 "go-wind-shop/api/gen/go/ai/service/v1"
	couponV1 "go-wind-shop/api/gen/go/coupon/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent"
	"go-wind-shop/app/core/service/internal/data/ent/aiprovider"
	"go-wind-shop/app/core/service/internal/data/ent/coupontemplate"
	"go-wind-shop/app/core/service/internal/data/ent/usercoupon"
	"go-wind-shop/pkg/task"
)

func TestAiKnowledgeService_IngestSearchDeleteReindex_StubPG(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()

	var failEmbed bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failEmbed {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":{"message":"embed down"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		var req struct {
			Input []string `json:"input"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		arr := make([]map[string]any, len(req.Input))
		for i := range req.Input {
			arr[i] = map[string]any{"object": "embedding", "index": i, "embedding": []float32{0.1, 0.2, 0.3}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"object": "list",
			"data":   arr,
			"model":  "text-embedding-3-small",
			"usage":  map[string]any{"prompt_tokens": 2, "total_tokens": 2},
		})
	}))
	defer srv.Close()

	provider := env.client.AiProvider.Create().
		SetName("EmbMock").
		SetModelType(aiprovider.ModelTypeCLOUD).
		SetAPIKey("sk-emb").
		SetBaseURL(srv.URL).
		SetModelName("text-embedding-3-small").
		SetIsDefault(true).
		SetIsEnabled(true).
		SaveX(env.ctx)

	var emptyRefs bool
	var failChunkInsert bool
	h := &stubDBHandler{
		onExec: func(query string, args []driver.NamedValue) (driver.Result, error) {
			if failChunkInsert && strings.Contains(query, "INSERT INTO sys_ai_chunks") {
				return nil, errors.New("chunk insert fail")
			}
			return driver.RowsAffected(1), nil
		},
		onQuery: func(query string, args []driver.NamedValue) stubQueryResult {
			switch {
			case strings.Contains(query, "FROM sys_ai_chunks c") && strings.Contains(query, "1 - (c.embedding"):
				return stubQueryResult{
					cols: []string{"content", "chunk_index", "doc_id", "score"},
					rows: [][]driver.Value{{"rag hit content", int64(0), int64(1), float64(0.88)}},
				}
			case strings.Contains(query, "SELECT c.id, c.content FROM sys_ai_chunks"):
				if emptyRefs {
					return stubQueryResult{cols: []string{"id", "content"}, rows: nil}
				}
				return stubQueryResult{
					cols: []string{"id", "content"},
					rows: [][]driver.Value{
						{int64(1), []byte("chunk 1")},
						{int64(2), []byte("chunk 2")},
					},
				}
			default:
				return stubQueryResult{}
			}
		},
	}
	stubDB := openStubDB(t, h)
	stubEC := entCrud.NewEntClient[*ent.Client](env.client, entsql.OpenDB(dialect.Postgres, stubDB))

	svc := NewAiKnowledgeService(
		bCtx,
		data.NewAiKnowledgeRepo(bCtx, stubEC),
		data.NewAiProviderRepo(bCtx, env.entClient),
		data.NewAiUsageLogRepo(bCtx, env.entClient),
		nil,
	)

	// Base with incomplete embedding config
	incompleteBase := env.client.AiKnowledgeBase.Create().SetName("NoConfig").SaveX(env.ctx)
	_, err := svc.UploadDoc(env.ctx, &aiV1.UploadAiDocRequest{
		BaseId:  incompleteBase.ID,
		Name:    "doc1",
		Content: "some content",
	})
	assert.Error(t, err)

	// Complete base
	base := env.client.AiKnowledgeBase.Create().
		SetName("ShopFAQ").
		SetProviderID(provider.ID).
		SetEmbeddingModel("text-embedding-3-small").
		SaveX(env.ctx)

	// UploadDoc success
	upResp, err := svc.UploadDoc(env.ctx, &aiV1.UploadAiDocRequest{
		BaseId:  base.ID,
		Name:    "faq.md",
		Content: "Return policy allows 30 days full refund.",
	})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, upResp.GetChunkCount(), uint32(1))

	// UploadDocFile success (txt) & bad ext
	b64 := []byte(base64.StdEncoding.EncodeToString([]byte("Shipping takes 2-3 business days.")))
	upFileResp, err := svc.UploadDocFile(env.ctx, &aiV1.UploadAiDocFileRequest{
		BaseId:        base.ID,
		FileName:      "shipping.txt",
		ContentBase64: b64,
	})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, upFileResp.GetChunkCount(), uint32(1))

	_, err = svc.UploadDocFile(env.ctx, &aiV1.UploadAiDocFileRequest{
		BaseId:        base.ID,
		FileName:      "bad.exe",
		ContentBase64: b64,
	})
	assert.Error(t, err)

	// ingestDoc embed failure marks doc FAILED
	failEmbed = true
	_, err = svc.UploadDoc(env.ctx, &aiV1.UploadAiDocRequest{
		BaseId:  base.ID,
		Name:    "fail-embed",
		Content: "boom",
	})
	assert.Error(t, err)
	failEmbed = false

	// ingestDoc chunk insert failure marks doc FAILED
	failChunkInsert = true
	_, err = svc.UploadDoc(env.ctx, &aiV1.UploadAiDocRequest{
		BaseId:  base.ID,
		Name:    "fail-chunk",
		Content: "boom",
	})
	assert.Error(t, err)
	failChunkInsert = false

	// Search success
	sResp, err := svc.Search(env.ctx, &aiV1.SearchAiKnowledgeRequest{
		BaseId: base.ID,
		Query:  "refund",
		TopK:   trans.Ptr(uint32(3)),
	})
	require.NoError(t, err)
	require.Len(t, sResp.GetHits(), 1)
	assert.Equal(t, "rag hit content", sResp.GetHits()[0].GetContent())

	// DeleteDoc success & not found
	_, err = svc.DeleteDoc(env.ctx, &aiV1.DeleteAiDocRequest{Id: upResp.GetDoc().GetId()})
	require.NoError(t, err)
	_, err = svc.DeleteDoc(env.ctx, &aiV1.DeleteAiDocRequest{Id: 999999})
	assert.Error(t, err)

	// ReindexDocsWorker: explicit base, all bases, empty refs, error base (continues)
	require.NoError(t, svc.ReindexDocsWorker("ai.doc.reindex", &task.AiDocReindexPayload{BaseID: base.ID}))
	emptyRefs = true
	require.NoError(t, svc.ReindexDocsWorker("ai.doc.reindex", &task.AiDocReindexPayload{BaseID: base.ID}))
	emptyRefs = false
	require.NoError(t, svc.ReindexDocsWorker("ai.doc.reindex", nil))
	require.NoError(t, svc.ReindexDocsWorker("ai.doc.reindex", &task.AiDocReindexPayload{BaseID: 999999}))
}

func TestUserCouponService_QuoteAllBranches(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	svc := NewUserCouponService(
		bCtx,
		data.NewUserCouponRepo(bCtx, env.entClient),
		data.NewCouponTemplateRepo(bCtx, env.entClient),
		env.entClient,
	)

	const userID int64 = 101
	const tenantID int64 = 1
	uCtx := newUserCtx(userID, tenantID)

	// Zero coupon id
	q0, err := svc.Quote(uCtx, &couponV1.QuoteRequest{})
	require.NoError(t, err)
	assert.False(t, q0.GetApplicable())

	// Missing coupon
	qMiss, err := svc.Quote(uCtx, &couponV1.QuoteRequest{UserCouponId: trans.Ptr(int64(99999))})
	require.NoError(t, err)
	assert.False(t, qMiss.GetApplicable())

	now := time.Now()
	seedTmpl := func(code string, status coupontemplate.Status, from, until time.Time, maxRed, redeemed, maxPerUser int32, currency string, val int64) *ent.CouponTemplate {
		_ = code
		return env.client.CouponTemplate.Create().
			SetTenantID(tenantID).
			SetStatus(status).
			SetDiscountType(coupontemplate.DiscountTypeCouponTemplateDiscountTypeFixedAmount).
			SetDiscountValue(val).
			SetValidFrom(from).
			SetValidUntil(until).
			SetMaxRedemptions(maxRed).
			SetRedeemedCount(redeemed).
			SetMaxRedemptionsPerUser(maxPerUser).
			SetCurrency(currency).
			SaveX(env.ctx)
	}
	seedUC := func(tmplID int64, st usercoupon.Status) *ent.UserCoupon {
		return env.client.UserCoupon.Create().
			SetTenantID(tenantID).
			SetUserID(userID).
			SetCouponTemplateID(tmplID).
			SetStatus(st).
			SaveX(env.ctx)
	}

	// USED coupon -> not applicable
	tActive := seedTmpl("ACT", coupontemplate.StatusCouponTemplateStatusActive, now.Add(-time.Hour), now.Add(time.Hour), 10, 0, 2, "CNY", 500)
	ucUsed := seedUC(tActive.ID, usercoupon.StatusUserCouponStatusUsed)
	q, err := svc.Quote(uCtx, &couponV1.QuoteRequest{UserCouponId: trans.Ptr(ucUsed.ID)})
	require.NoError(t, err)
	assert.False(t, q.GetApplicable())

	// Inactive template -> not applicable
	tInact := seedTmpl("INACT", coupontemplate.StatusCouponTemplateStatusInactive, now.Add(-time.Hour), now.Add(time.Hour), 10, 0, 2, "CNY", 500)
	ucInact := seedUC(tInact.ID, usercoupon.StatusUserCouponStatusUnused)
	q, err = svc.Quote(uCtx, &couponV1.QuoteRequest{UserCouponId: trans.Ptr(ucInact.ID)})
	require.NoError(t, err)
	assert.False(t, q.GetApplicable())

	// Expired template -> not applicable
	tExp := seedTmpl("EXP", coupontemplate.StatusCouponTemplateStatusActive, now.Add(-48*time.Hour), now.Add(-24*time.Hour), 10, 0, 2, "CNY", 500)
	ucExp := seedUC(tExp.ID, usercoupon.StatusUserCouponStatusUnused)
	q, err = svc.Quote(uCtx, &couponV1.QuoteRequest{UserCouponId: trans.Ptr(ucExp.ID)})
	require.NoError(t, err)
	assert.False(t, q.GetApplicable())

	// Max redemptions hit -> not applicable
	tMax := seedTmpl("MAX", coupontemplate.StatusCouponTemplateStatusActive, now.Add(-time.Hour), now.Add(time.Hour), 5, 5, 2, "CNY", 500)
	ucMax := seedUC(tMax.ID, usercoupon.StatusUserCouponStatusUnused)
	q, err = svc.Quote(uCtx, &couponV1.QuoteRequest{UserCouponId: trans.Ptr(ucMax.ID)})
	require.NoError(t, err)
	assert.False(t, q.GetApplicable())

	// Per-user limit hit -> not applicable
	tPerUser := seedTmpl("PU", coupontemplate.StatusCouponTemplateStatusActive, now.Add(-time.Hour), now.Add(time.Hour), 10, 0, 1, "CNY", 500)
	_ = seedUC(tPerUser.ID, usercoupon.StatusUserCouponStatusUsed)
	ucPU := seedUC(tPerUser.ID, usercoupon.StatusUserCouponStatusUnused)
	q, err = svc.Quote(uCtx, &couponV1.QuoteRequest{UserCouponId: trans.Ptr(ucPU.ID)})
	require.NoError(t, err)
	assert.False(t, q.GetApplicable())

	// Seed product + SKU + price + cart + cart item for valid quote
	prod := env.client.Product.Create().SaveX(env.ctx)
	sku := env.client.Sku.Create().SetProductID(prod.ID).SetSkuCode("QSKU-1").SetStockQty(10).SaveX(env.ctx)
	env.client.SkuPrice.Create().SetSkuID(sku.ID).SetCurrency("CNY").SetAmount("2000").SaveX(env.ctx)
	cart := env.client.Cart.Create().SetTenantID(tenantID).SetUserID(userID).SaveX(env.ctx)
	env.client.CartItem.Create().SetTenantID(tenantID).SetUserID(userID).SetCartID(cart.ID).SetSkuID(sku.ID).SetQuantity(2).SaveX(env.ctx)

	// Non-CNY template -> not applicable
	tUSD := seedTmpl("USD", coupontemplate.StatusCouponTemplateStatusActive, now.Add(-time.Hour), now.Add(time.Hour), 10, 0, 2, "USD", 500)
	ucUSD := seedUC(tUSD.ID, usercoupon.StatusUserCouponStatusUnused)
	q, err = svc.Quote(uCtx, &couponV1.QuoteRequest{UserCouponId: trans.Ptr(ucUSD.ID)})
	require.NoError(t, err)
	assert.False(t, q.GetApplicable())

	// Applicable fixed discount (4000 - 500 = 3500)
	ucOK := seedUC(tActive.ID, usercoupon.StatusUserCouponStatusUnused)
	q, err = svc.Quote(uCtx, &couponV1.QuoteRequest{UserCouponId: trans.Ptr(ucOK.ID)})
	require.NoError(t, err)
	assert.True(t, q.GetApplicable())
	assert.Equal(t, int64(4000), q.GetPreDiscountTotal())
	assert.Equal(t, int64(500), q.GetDiscount())
	assert.Equal(t, int64(3500), q.GetPostDiscountTotal())
}
