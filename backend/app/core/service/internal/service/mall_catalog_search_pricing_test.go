package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent/product"
	"go-wind-shop/app/core/service/internal/data/ent/promotion"
	"go-wind-shop/pkg/task"
)

// fakeProductSearchBackend is an in-memory data.ProductSearchBackend for testing ProductSearchService.
type fakeProductSearchBackend struct {
	mu sync.Mutex

	exists    bool
	existsErr error
	existsCh  chan struct{}

	ensureErr error

	indexedDocs []*data.ProductDocument
	indexErr    error

	deletedCalls []struct {
		productID int64
		languages []string
	}
	deleteErr error

	searchResult *data.ProductSearchResult
	searchErr    error
	lastStatus   string
	lastLang     string
	lastSize     int

	docRefs []data.ProductDocRef
	refsErr error
	refsCh  chan struct{}

	suggestions []data.ProductSuggestion
	suggestErr  error
}

func (f *fakeProductSearchBackend) Engine() string { return "fake" }

func (f *fakeProductSearchBackend) EnsureIndex(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ensureErr
}

func (f *fakeProductSearchBackend) IndexProduct(ctx context.Context, doc *data.ProductDocument) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.indexErr != nil {
		return f.indexErr
	}
	f.indexedDocs = append(f.indexedDocs, doc)
	return nil
}

func (f *fakeProductSearchBackend) DeleteProduct(ctx context.Context, productID int64, languages []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deletedCalls = append(f.deletedCalls, struct {
		productID int64
		languages []string
	}{productID: productID, languages: languages})
	return f.deleteErr
}

func (f *fakeProductSearchBackend) IndexExists(ctx context.Context) (bool, error) {
	f.mu.Lock()
	exists, err, ch := f.exists, f.existsErr, f.existsCh
	f.existsCh = nil
	f.mu.Unlock()
	if ch != nil {
		close(ch)
	}
	return exists, err
}

func (f *fakeProductSearchBackend) SearchProducts(ctx context.Context, query, language, status string, page, pageSize int) (*data.ProductSearchResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastLang = language
	f.lastStatus = status
	if f.searchErr != nil {
		return nil, f.searchErr
	}
	return f.searchResult, nil
}

func (f *fakeProductSearchBackend) ListAllProductDocRefs(ctx context.Context) ([]data.ProductDocRef, error) {
	f.mu.Lock()
	refs, err, ch := f.docRefs, f.refsErr, f.refsCh
	f.refsCh = nil
	f.mu.Unlock()
	if ch != nil {
		close(ch)
	}
	return refs, err
}

func (f *fakeProductSearchBackend) SuggestProductNames(ctx context.Context, query, language, status string, size int) ([]data.ProductSuggestion, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastLang = language
	f.lastStatus = status
	f.lastSize = size
	if f.suggestErr != nil {
		return nil, f.suggestErr
	}
	return f.suggestions, nil
}

func TestPromotionPricing_InTx(t *testing.T) {
	env := newTestEntEnv(t)
	now := time.Now()
	from := now.Add(-time.Hour)
	until := now.Add(time.Hour)

	// Seed special price promotions for product 1001
	// 1. Nil/zero special price -> ignored
	_, err := env.client.Promotion.Create().
		SetTenantID(1).
		SetStatus(promotion.StatusPromotionStatusActive).
		SetPromoType(promotion.PromoTypePromotionTypeSpecialPrice).
		SetProductID(1001).
		SetSpecialPrice(0).
		SetCurrency("CNY").
		SetPriority(100).
		SetValidFrom(from).
		SetValidUntil(until).
		Save(env.ctx)
	require.NoError(t, err)

	// 2. Wrong currency -> ignored
	_, err = env.client.Promotion.Create().
		SetTenantID(1).
		SetStatus(promotion.StatusPromotionStatusActive).
		SetPromoType(promotion.PromoTypePromotionTypeSpecialPrice).
		SetProductID(1001).
		SetSpecialPrice(100).
		SetCurrency("USD").
		SetPriority(99).
		SetValidFrom(from).
		SetValidUntil(until).
		Save(env.ctx)
	require.NoError(t, err)

	// 3. Wrong tenant -> ignored when tenantId=1
	_, err = env.client.Promotion.Create().
		SetTenantID(2).
		SetStatus(promotion.StatusPromotionStatusActive).
		SetPromoType(promotion.PromoTypePromotionTypeSpecialPrice).
		SetProductID(1001).
		SetSpecialPrice(200).
		SetCurrency("CNY").
		SetPriority(98).
		SetValidFrom(from).
		SetValidUntil(until).
		Save(env.ctx)
	require.NoError(t, err)

	// 4. Valid lower priority
	_, err = env.client.Promotion.Create().
		SetTenantID(1).
		SetStatus(promotion.StatusPromotionStatusActive).
		SetPromoType(promotion.PromoTypePromotionTypeSpecialPrice).
		SetProductID(1001).
		SetSpecialPrice(800).
		SetCurrency("CNY").
		SetPriority(5).
		SetValidFrom(from).
		SetValidUntil(until).
		Save(env.ctx)
	require.NoError(t, err)

	// 5. Valid higher priority (first created -> smaller ID, wins tie-break)
	_, err = env.client.Promotion.Create().
		SetTenantID(1).
		SetStatus(promotion.StatusPromotionStatusActive).
		SetPromoType(promotion.PromoTypePromotionTypeSpecialPrice).
		SetProductID(1001).
		SetSpecialPrice(650).
		SetCurrency("CNY").
		SetPriority(10).
		SetValidFrom(from).
		SetValidUntil(until).
		Save(env.ctx)
	require.NoError(t, err)

	// 6. Valid same higher priority (larger ID -> loses tie-break)
	_, err = env.client.Promotion.Create().
		SetTenantID(1).
		SetStatus(promotion.StatusPromotionStatusActive).
		SetPromoType(promotion.PromoTypePromotionTypeSpecialPrice).
		SetProductID(1001).
		SetSpecialPrice(500).
		SetCurrency("CNY").
		SetPriority(10).
		SetValidFrom(from).
		SetValidUntil(until).
		Save(env.ctx)
	require.NoError(t, err)

	// 7. Only invalid special price for product 1002 -> best == nil
	_, err = env.client.Promotion.Create().
		SetTenantID(1).
		SetStatus(promotion.StatusPromotionStatusActive).
		SetPromoType(promotion.PromoTypePromotionTypeSpecialPrice).
		SetProductID(1002).
		SetSpecialPrice(100).
		SetCurrency("EUR").
		SetPriority(1).
		SetValidFrom(from).
		SetValidUntil(until).
		Save(env.ctx)
	require.NoError(t, err)

	// Seed full reduction promotions
	_, err = env.client.Promotion.Create().
		SetTenantID(1).
		SetStatus(promotion.StatusPromotionStatusActive).
		SetPromoType(promotion.PromoTypePromotionTypeFullReduction).
		SetThresholdAmount(1000).
		SetReductionAmount(150).
		SetCurrency("CNY").
		SetValidFrom(from).
		SetValidUntil(until).
		Save(env.ctx)
	require.NoError(t, err)

	_, err = env.client.Promotion.Create().
		SetTenantID(1).
		SetStatus(promotion.StatusPromotionStatusActive).
		SetPromoType(promotion.PromoTypePromotionTypeFullReduction).
		SetThresholdAmount(500).
		SetReductionAmount(800). // exceeds originalAmount=600 -> capped
		SetCurrency("CNY").
		SetValidFrom(from).
		SetValidUntil(until).
		Save(env.ctx)
	require.NoError(t, err)

	_, err = env.client.Promotion.Create().
		SetTenantID(1).
		SetStatus(promotion.StatusPromotionStatusActive).
		SetPromoType(promotion.PromoTypePromotionTypeFullReduction).
		SetThresholdAmount(100).
		SetReductionAmount(999).
		SetCurrency("USD"). // wrong currency
		SetValidFrom(from).
		SetValidUntil(until).
		Save(env.ctx)
	require.NoError(t, err)

	tx, err := env.client.Tx(env.ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()

	// productId == 0
	price, ok := activeSpecialPriceInTx(env.ctx, tx, 1, 0, "CNY", now)
	assert.False(t, ok)
	assert.Equal(t, int64(0), price)

	// no promos for product 9999
	price, ok = activeSpecialPriceInTx(env.ctx, tx, 1, 9999, "CNY", now)
	assert.False(t, ok)
	assert.Equal(t, int64(0), price)

	// promos exist but all filtered out -> best == nil
	price, ok = activeSpecialPriceInTx(env.ctx, tx, 1, 1002, "CNY", now)
	assert.False(t, ok)
	assert.Equal(t, int64(0), price)

	// highest priority + smallest ID wins (650)
	price, ok = activeSpecialPriceInTx(env.ctx, tx, 1, 1001, "CNY", now)
	assert.True(t, ok)
	assert.Equal(t, int64(650), price)

	// originalAmount <= 0 -> 0
	assert.Equal(t, int64(0), computeFullReductionInTx(env.ctx, tx, 1, "CNY", 0))
	assert.Equal(t, int64(0), computeFullReductionInTx(env.ctx, tx, 1, "CNY", -10))

	// reduction capped at originalAmount
	assert.Equal(t, int64(600), computeFullReductionInTx(env.ctx, tx, 1, "CNY", 600))

	// tenantId == 0 and EUR currency -> 0
	assert.Equal(t, int64(0), computeFullReductionInTx(env.ctx, tx, 0, "EUR", 2000))

	// normal match with tenantId == 1 (800 > 150)
	assert.Equal(t, int64(800), computeFullReductionInTx(env.ctx, tx, 1, "CNY", 1500))

	// Canceled context exercises query error returns
	canceledCtx, cancel := context.WithCancel(env.ctx)
	cancel()
	price, ok = activeSpecialPriceInTx(canceledCtx, tx, 1, 1001, "CNY", now)
	assert.False(t, ok)
	assert.Equal(t, int64(0), price)
	assert.Equal(t, int64(0), computeFullReductionInTx(canceledCtx, tx, 1, "CNY", 1000))
}

func TestBrand_Category_PA_PAV_TranslationsAndErrors(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()

	_, err := env.client.Language.Create().SetLanguageCode("en").SetLanguageName("English").SetNativeName("English").Save(env.ctx)
	require.NoError(t, err)
	_, err = env.client.Language.Create().SetLanguageCode("zh-CN").SetLanguageName("Chinese").SetNativeName("中文").Save(env.ctx)
	require.NoError(t, err)

	// BrandService: create, error paths, full translation lifecycle (skip Delete due to SQLite single-conn tx deadlock)
	bSvc := NewBrandService(bCtx, data.NewBrandRepo(bCtx, env.entClient, data.NewBrandTranslationRepo(bCtx, env.entClient)))
	_, err = bSvc.Create(env.ctx, &catalogV1.CreateBrandRequest{})
	assert.Error(t, err)
	_, err = bSvc.Update(env.ctx, &catalogV1.UpdateBrandRequest{})
	assert.Error(t, err)
	_, err = bSvc.Update(env.ctx, &catalogV1.UpdateBrandRequest{Id: 99999, Data: &catalogV1.Brand{SortOrder: trans.Ptr(uint32(1))}})
	assert.Error(t, err)

	bEnt, err := env.client.Brand.Create().SetSortOrder(1).Save(env.ctx)
	require.NoError(t, err)
	bTr, err := bSvc.CreateTranslation(env.ctx, &catalogV1.CreateBrandTranslationRequest{
		Data: &catalogV1.BrandTranslation{
			BrandId:      trans.Ptr(bEnt.ID),
			LanguageCode: trans.Ptr("zh-CN"),
			Name:         trans.Ptr("耐克"),
		},
	})
	require.NoError(t, err)
	require.NotNil(t, bTr)

	existsResp, err := bSvc.TranslationExists(env.ctx, &catalogV1.BrandTranslationExistsRequest{BrandId: bEnt.ID, LanguageCode: "zh-CN"})
	require.NoError(t, err)
	assert.True(t, existsResp.GetExists())

	_, err = bSvc.GetTranslation(env.ctx, &catalogV1.GetBrandRequest{QueryBy: &catalogV1.GetBrandRequest_Id{Id: bEnt.ID}, Locale: trans.Ptr("zh-CN")})
	require.NoError(t, err)

	_, err = bSvc.UpdateTranslation(env.ctx, &catalogV1.UpdateBrandTranslationRequest{
		Id: bTr.GetId(),
		Data: &catalogV1.BrandTranslation{
			BrandId:      trans.Ptr(bEnt.ID),
			LanguageCode: trans.Ptr("zh-CN"),
			Name:         trans.Ptr("耐克-更新"),
		},
	})
	require.NoError(t, err)

	_, err = bSvc.DeleteTranslation(env.ctx, &catalogV1.DeleteBrandTranslationRequest{
		QueryBy: &catalogV1.DeleteBrandTranslationRequest_Id{Id: bTr.GetId()},
	})
	require.NoError(t, err)
	_, err = bSvc.DeleteTranslation(env.ctx, &catalogV1.DeleteBrandTranslationRequest{})
	assert.Error(t, err)

	canceledCtx, cancel := context.WithCancel(env.ctx)
	cancel()
	_, err = bSvc.TranslationExists(canceledCtx, &catalogV1.BrandTranslationExistsRequest{BrandId: bEnt.ID, LanguageCode: "zh-CN"})
	assert.Error(t, err)

	// CategoryService
	cSvc := NewCategoryService(bCtx, data.NewCategoryRepo(bCtx, env.entClient, data.NewCategoryTranslationRepo(bCtx, env.entClient)))
	_, err = cSvc.Create(env.ctx, &catalogV1.CreateCategoryRequest{})
	assert.Error(t, err)
	_, err = cSvc.Update(env.ctx, &catalogV1.UpdateCategoryRequest{})
	assert.Error(t, err)
	_, err = cSvc.Update(env.ctx, &catalogV1.UpdateCategoryRequest{Id: 99999, Data: &catalogV1.Category{SortOrder: trans.Ptr(uint32(1))}})
	assert.Error(t, err)

	cEnt, err := env.client.Category.Create().SetSortOrder(1).Save(env.ctx)
	require.NoError(t, err)
	cTr, err := cSvc.CreateTranslation(env.ctx, &catalogV1.CreateCategoryTranslationRequest{
		Data: &catalogV1.CategoryTranslation{
			CategoryId:   trans.Ptr(cEnt.ID),
			LanguageCode: trans.Ptr("zh-CN"),
			Name:         trans.Ptr("鞋类"),
		},
	})
	require.NoError(t, err)
	require.NotNil(t, cTr)

	cExists, err := cSvc.TranslationExists(env.ctx, &catalogV1.CategoryTranslationExistsRequest{CategoryId: cEnt.ID, LanguageCode: "zh-CN"})
	require.NoError(t, err)
	assert.True(t, cExists.GetExists())

	_, err = cSvc.GetTranslation(env.ctx, &catalogV1.GetCategoryRequest{QueryBy: &catalogV1.GetCategoryRequest_Id{Id: cEnt.ID}, Locale: trans.Ptr("zh-CN")})
	require.NoError(t, err)

	_, err = cSvc.UpdateTranslation(env.ctx, &catalogV1.UpdateCategoryTranslationRequest{
		Id: cTr.GetId(),
		Data: &catalogV1.CategoryTranslation{
			CategoryId:   trans.Ptr(cEnt.ID),
			LanguageCode: trans.Ptr("zh-CN"),
			Name:         trans.Ptr("鞋类-更新"),
		},
	})
	require.NoError(t, err)

	_, err = cSvc.DeleteTranslation(env.ctx, &catalogV1.DeleteCategoryTranslationRequest{
		QueryBy: &catalogV1.DeleteCategoryTranslationRequest_Id{Id: cTr.GetId()},
	})
	require.NoError(t, err)
	_, err = cSvc.DeleteTranslation(env.ctx, &catalogV1.DeleteCategoryTranslationRequest{})
	assert.Error(t, err)
	_, err = cSvc.TranslationExists(canceledCtx, &catalogV1.CategoryTranslationExistsRequest{CategoryId: cEnt.ID, LanguageCode: "zh-CN"})
	assert.Error(t, err)

	// ProductAttributeService
	paSvc := NewProductAttributeService(bCtx, data.NewProductAttributeRepo(bCtx, env.entClient, data.NewProductAttributeTranslationRepo(bCtx, env.entClient)))
	_, err = paSvc.Create(env.ctx, &catalogV1.CreateProductAttributeRequest{})
	assert.Error(t, err)
	_, err = paSvc.Update(env.ctx, &catalogV1.UpdateProductAttributeRequest{})
	assert.Error(t, err)
	_, err = paSvc.Update(env.ctx, &catalogV1.UpdateProductAttributeRequest{Id: 99999, Data: &catalogV1.ProductAttribute{SortOrder: trans.Ptr(uint32(1))}})
	assert.Error(t, err)

	paEnt, err := env.client.ProductAttribute.Create().SetSortOrder(1).Save(env.ctx)
	require.NoError(t, err)
	paTr, err := paSvc.CreateTranslation(env.ctx, &catalogV1.CreateProductAttributeTranslationRequest{
		Data: &catalogV1.ProductAttributeTranslation{
			AttributeId:  trans.Ptr(paEnt.ID),
			LanguageCode: trans.Ptr("zh-CN"),
			Name:         trans.Ptr("颜色"),
		},
	})
	require.NoError(t, err)
	require.NotNil(t, paTr)

	paExists, err := paSvc.TranslationExists(env.ctx, &catalogV1.ProductAttributeTranslationExistsRequest{AttributeId: paEnt.ID, LanguageCode: "zh-CN"})
	require.NoError(t, err)
	assert.True(t, paExists.GetExists())

	_, err = paSvc.GetTranslation(env.ctx, &catalogV1.GetProductAttributeRequest{QueryBy: &catalogV1.GetProductAttributeRequest_Id{Id: paEnt.ID}, Locale: trans.Ptr("zh-CN")})
	require.NoError(t, err)

	_, err = paSvc.UpdateTranslation(env.ctx, &catalogV1.UpdateProductAttributeTranslationRequest{
		Id: paTr.GetId(),
		Data: &catalogV1.ProductAttributeTranslation{
			AttributeId:  trans.Ptr(paEnt.ID),
			LanguageCode: trans.Ptr("zh-CN"),
			Name:         trans.Ptr("颜色-更新"),
		},
	})
	require.NoError(t, err)

	_, err = paSvc.DeleteTranslation(env.ctx, &catalogV1.DeleteProductAttributeTranslationRequest{
		QueryBy: &catalogV1.DeleteProductAttributeTranslationRequest_Id{Id: paTr.GetId()},
	})
	require.NoError(t, err)
	_, err = paSvc.DeleteTranslation(env.ctx, &catalogV1.DeleteProductAttributeTranslationRequest{})
	assert.Error(t, err)
	_, err = paSvc.TranslationExists(canceledCtx, &catalogV1.ProductAttributeTranslationExistsRequest{AttributeId: paEnt.ID, LanguageCode: "zh-CN"})
	assert.Error(t, err)

	// ProductAttributeValueService
	pavSvc := NewProductAttributeValueService(bCtx, data.NewProductAttributeValueRepo(bCtx, env.entClient, data.NewProductAttributeValueTranslationRepo(bCtx, env.entClient)))
	_, err = pavSvc.Create(env.ctx, &catalogV1.CreateProductAttributeValueRequest{})
	assert.Error(t, err)
	_, err = pavSvc.Update(env.ctx, &catalogV1.UpdateProductAttributeValueRequest{})
	assert.Error(t, err)
	_, err = pavSvc.Update(env.ctx, &catalogV1.UpdateProductAttributeValueRequest{Id: 99999, Data: &catalogV1.ProductAttributeValue{SortOrder: trans.Ptr(uint32(1))}})
	assert.Error(t, err)

	pavEnt, err := env.client.ProductAttributeValue.Create().SetAttributeID(paEnt.ID).SetSortOrder(1).Save(env.ctx)
	require.NoError(t, err)
	pavTr, err := pavSvc.CreateTranslation(env.ctx, &catalogV1.CreateProductAttributeValueTranslationRequest{
		Data: &catalogV1.ProductAttributeValueTranslation{
			ValueId:      trans.Ptr(pavEnt.ID),
			LanguageCode: trans.Ptr("zh-CN"),
			DisplayName:  trans.Ptr("红色"),
		},
	})
	require.NoError(t, err)
	require.NotNil(t, pavTr)

	pavExists, err := pavSvc.TranslationExists(env.ctx, &catalogV1.ProductAttributeValueTranslationExistsRequest{ValueId: pavEnt.ID, LanguageCode: "zh-CN"})
	require.NoError(t, err)
	assert.True(t, pavExists.GetExists())

	_, err = pavSvc.GetTranslation(env.ctx, &catalogV1.GetProductAttributeValueRequest{QueryBy: &catalogV1.GetProductAttributeValueRequest_Id{Id: pavEnt.ID}, Locale: trans.Ptr("zh-CN")})
	require.NoError(t, err)

	_, err = pavSvc.UpdateTranslation(env.ctx, &catalogV1.UpdateProductAttributeValueTranslationRequest{
		Id: pavTr.GetId(),
		Data: &catalogV1.ProductAttributeValueTranslation{
			ValueId:      trans.Ptr(pavEnt.ID),
			LanguageCode: trans.Ptr("zh-CN"),
			DisplayName:  trans.Ptr("深红色"),
		},
	})
	require.NoError(t, err)

	_, err = pavSvc.DeleteTranslation(env.ctx, &catalogV1.DeleteProductAttributeValueTranslationRequest{
		QueryBy: &catalogV1.DeleteProductAttributeValueTranslationRequest_Id{Id: pavTr.GetId()},
	})
	require.NoError(t, err)
	_, err = pavSvc.DeleteTranslation(env.ctx, &catalogV1.DeleteProductAttributeValueTranslationRequest{})
	assert.Error(t, err)
	_, err = pavSvc.TranslationExists(canceledCtx, &catalogV1.ProductAttributeValueTranslationExistsRequest{ValueId: pavEnt.ID, LanguageCode: "zh-CN"})
	assert.Error(t, err)
}

func TestProductSearchService_FullCoverage(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()

	_, err := env.client.Language.Create().SetLanguageCode("zh-CN").SetLanguageName("Chinese").SetNativeName("中文").Save(env.ctx)
	require.NoError(t, err)

	// Seed an ACTIVE product with translation
	activeProd, err := env.client.Product.Create().
		SetStatus(product.StatusProductStatusActive).
		Save(env.ctx)
	require.NoError(t, err)
	_, err = env.client.ProductTranslation.Create().
		SetProductID(activeProd.ID).
		SetLanguageCode("zh-CN").
		SetName("测试手机").
		SetSlug("test-phone").
		Save(env.ctx)
	require.NoError(t, err)

	// Seed a DRAFT product with translation (should trigger cleanup delete on reindex)
	draftProd, err := env.client.Product.Create().
		SetStatus(product.StatusProductStatusDraft).
		Save(env.ctx)
	require.NoError(t, err)
	_, err = env.client.ProductTranslation.Create().
		SetProductID(draftProd.ID).
		SetLanguageCode("zh-CN").
		SetName("草稿商品").
		SetSlug("draft-prod").
		Save(env.ctx)
	require.NoError(t, err)

	backend := &fakeProductSearchBackend{
		searchResult: &data.ProductSearchResult{Total: 1, Hits: []data.ProductSearchHit{{ProductID: "1", Language: "zh-CN", Name: "测试手机"}}},
		suggestions:  []data.ProductSuggestion{{ProductId: activeProd.ID, Name: "测试手机"}},
	}
	searchRepo := data.NewProductSearchRepo(bCtx, backend)
	productRepo := data.NewProductRepo(bCtx, env.entClient, data.NewProductTranslationRepo(bCtx, env.entClient))
	svc := NewProductSearchService(bCtx, searchRepo, productRepo)

	// Search
	res, err := svc.Search(env.ctx, "手机", "zh-CN", 0, 10)
	require.NoError(t, err)
	assert.Equal(t, 1, res.Total)
	assert.Equal(t, "PRODUCT_STATUS_ACTIVE", backend.lastStatus)

	// SearchSuggestions defaults & explicit
	sug, err := svc.SearchSuggestions(env.ctx, "测", "", 0)
	require.NoError(t, err)
	assert.Len(t, sug, 1)
	assert.Equal(t, "zh-CN", backend.lastLang)
	assert.Equal(t, 8, backend.lastSize)
	_, err = svc.SearchSuggestions(env.ctx, "测", "en", 5)
	require.NoError(t, err)
	assert.Equal(t, "en", backend.lastLang)
	assert.Equal(t, 5, backend.lastSize)

	// ReindexProduct guards
	assert.NoError(t, svc.ReindexProduct("search.reindex", nil))
	assert.NoError(t, svc.ReindexProduct("search.reindex", &task.SearchReindexPayload{Entity: "brand", ID: 1, Op: "index"}))
	assert.NoError(t, svc.ReindexProduct("search.reindex", &task.SearchReindexPayload{Entity: "product", ID: 1, Op: "noop"}))

	// ReindexProduct delete: no languages
	assert.NoError(t, svc.ReindexProduct("search.reindex", &task.SearchReindexPayload{Entity: "product", ID: 99999, Op: "delete"}))
	// ReindexProduct delete: with languages (success & error)
	assert.NoError(t, svc.ReindexProduct("search.reindex", &task.SearchReindexPayload{Entity: "product", ID: activeProd.ID, Op: "delete"}))
	backend.deleteErr = errors.New("delete boom")
	assert.Error(t, svc.ReindexProduct("search.reindex", &task.SearchReindexPayload{Entity: "product", ID: activeProd.ID, Op: "delete"}))
	backend.deleteErr = nil

	// ReindexProduct index: missing product (no languages)
	assert.NoError(t, svc.ReindexProduct("search.reindex", &task.SearchReindexPayload{Entity: "product", ID: 99999, Op: "index"}))
	// ReindexProduct index: draft product (cleanup languages, success & error)
	assert.NoError(t, svc.ReindexProduct("search.reindex", &task.SearchReindexPayload{Entity: "product", ID: draftProd.ID, Op: "index"}))
	backend.deleteErr = errors.New("cleanup boom")
	assert.Error(t, svc.ReindexProduct("search.reindex", &task.SearchReindexPayload{Entity: "product", ID: draftProd.ID, Op: "index"}))
	backend.deleteErr = nil

	// ReindexProduct index: active product (EnsureIndex error, IndexProduct error, success)
	backend.ensureErr = errors.New("ensure boom")
	assert.Error(t, svc.ReindexProduct("search.reindex", &task.SearchReindexPayload{Entity: "product", ID: activeProd.ID, Op: "index"}))
	backend.ensureErr = nil
	backend.indexErr = errors.New("index boom")
	assert.Error(t, svc.ReindexProduct("search.reindex", &task.SearchReindexPayload{Entity: "product", ID: activeProd.ID, Op: "index"}))
	backend.indexErr = nil
	assert.NoError(t, svc.ReindexProduct("search.reindex", &task.SearchReindexPayload{Entity: "product", ID: activeProd.ID, Op: "index"}))
	require.NotEmpty(t, backend.indexedDocs)

	// ReindexProduct index: invalid id (0) triggers GetReindexDocuments error
	assert.Error(t, svc.ReindexProduct("search.reindex", &task.SearchReindexPayload{Entity: "product", ID: 0, Op: "index"}))

	// HandleReindexAll / ReindexAll with orphan cleanup (valid orphan, expected doc, malformed doc)
	backend.docRefs = []data.ProductDocRef{
		{ProductID: "1", Language: "zh-CN"},
		{ProductID: "8888", Language: "en"},
		{ProductID: "not-a-number", Language: "zh-CN"},
	}
	assert.NoError(t, svc.HandleReindexAll("search.reindex_all", &task.SearchReindexAllTaskData{}))

	// ReindexAll with upsert failure and orphan delete failure (should still return nil)
	backend.indexErr = errors.New("upsert boom")
	backend.deleteErr = errors.New("orphan delete boom")
	assert.NoError(t, svc.ReindexAll(env.ctx))
	backend.indexErr = nil
	backend.deleteErr = nil

	// ReindexAll with ListAllProductDocRefs error (logged, returns nil)
	backend.refsErr = errors.New("refs boom")
	assert.NoError(t, svc.ReindexAll(env.ctx))
	backend.refsErr = nil

	// BootstrapSearchIndex: index already exists
	done := make(chan struct{})
	backend.exists = true
	backend.existsCh = done
	svc.BootstrapSearchIndex()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("BootstrapSearchIndex (exists=true) timed out")
	}

	// BootstrapSearchIndex: index missing -> runs initial ReindexAll
	refsDone := make(chan struct{})
	backend.exists = false
	backend.refsCh = refsDone
	svc.BootstrapSearchIndex()
	select {
	case <-refsDone:
	case <-time.After(2 * time.Second):
		t.Fatal("BootstrapSearchIndex (exists=false) timed out")
	}
}
