package data

import (
	"context"
	"errors"

	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"go-wind-shop/pkg/logx"
)

// ============================================================================
// 商品搜索 Repo —— 统一封装可切换的搜索引擎后端（OpenSearch / Meilisearch / Typesense）
//
// 安全模型：
//   - 搜索强制带 status + language 过滤，调用方无法覆盖
//   - status 在 service 层硬编码为 PRODUCT_STATUS_ACTIVE（前台只显示上架）
//   - 仅回传最小字段集（product_id / language / name / image_url）
//   - 商品是全局共享目录（mall_products 无 TenantID mixin），文档无 tenant_id
// ============================================================================

const (
	productSearchIndexName     = "products"
	productSearchTemplateName  = "products_template"
	productSearchTemplatePrio  = 100
	maxProductSearchPageSize   = 50
	maxProductSearchResultFrom = 10000

	SearchEngineOpenSearch  = "opensearch"
	SearchEngineMeilisearch = "meilisearch"
	SearchEngineTypesense   = "typesense"
)

// ProductDocument 是写入搜索引擎 products 索引的文档结构。
// 无 tenant_id（商品全局共享）。status 固定为 ACTIVE（非 ACTIVE 不入索引）。
type ProductDocument struct {
	ProductID        string `json:"product_id"`        // 必填
	Language         string `json:"language"`          // 必填，搜索强制过滤
	Status           string `json:"status"`            // 必填，搜索强制过滤（前台仅 ACTIVE）
	Name             string `json:"name"`              // 全文检索字段
	ShortDescription string `json:"short_description"` // 全文检索字段
	LongDescription  string `json:"long_description"`  // 全文检索字段
	ImageURL         string `json:"image_url"`         // locale 无关主图 URL（展示用，非检索字段）
}

// ProductSuggestion 搜索联想候选项（最小字段集）。
type ProductSuggestion struct {
	ProductId int64  `json:"product_id"`
	Name      string `json:"name"`
	ImageUrl  string `json:"image_url"`
}

// ProductDocRef 是扫描索引得到的文档坐标（全量重索引的孤儿清扫用）。
type ProductDocRef struct {
	ProductID string
	Language  string
}

// ProductSearchHit 是搜索结果中的单条命中，只暴露最小字段集。
type ProductSearchHit struct {
	ProductID string
	Language  string
	Name      string
	ImageURL  string
	Score     float64
}

// ProductSearchResult 是搜索返回。
type ProductSearchResult struct {
	Total int
	Hits  []ProductSearchHit
}

// ProductSearchBackend 抽象底层搜索引擎实现（OpenSearch / Meilisearch / Typesense）。
type ProductSearchBackend interface {
	Engine() string
	EnsureIndex(ctx context.Context) error
	IndexProduct(ctx context.Context, doc *ProductDocument) error
	DeleteProduct(ctx context.Context, productID int64, languages []string) error
	IndexExists(ctx context.Context) (bool, error)
	SearchProducts(ctx context.Context, query, language, status string, page, pageSize int) (*ProductSearchResult, error)
	ListAllProductDocRefs(ctx context.Context) ([]ProductDocRef, error)
	SuggestProductNames(ctx context.Context, query, language, status string, size int) ([]ProductSuggestion, error)
}

type ProductSearchRepo struct {
	backend ProductSearchBackend
	log     *logx.Helper
}

func NewProductSearchRepo(ctx *bootstrap.Context, backend ProductSearchBackend) *ProductSearchRepo {
	return &ProductSearchRepo{
		log:     logx.New(ctx.NewLoggerHelper("product-search/repo/core-service")),
		backend: backend,
	}
}

// Engine 返回当前启用的搜索引擎名称。
func (r *ProductSearchRepo) Engine() string {
	if r == nil || r.backend == nil {
		return ""
	}
	return r.backend.Engine()
}

// EnsureIndexTemplate 幂等确保 products 索引/集合及其映射设置就绪。
func (r *ProductSearchRepo) EnsureIndexTemplate(ctx context.Context) error {
	if r == nil || r.backend == nil {
		return errors.New("search backend is nil")
	}
	return r.backend.EnsureIndex(ctx)
}

// IndexProduct 将一个商品的某个语言翻译 upsert 到搜索引擎。
// 文档 id = {product_id}_{language}。
func (r *ProductSearchRepo) IndexProduct(ctx context.Context, doc *ProductDocument) error {
	if r == nil || r.backend == nil {
		return errors.New("search backend is nil")
	}
	return r.backend.IndexProduct(ctx, doc)
}

// DeleteProduct 删除指定商品在搜索引擎中的所有已索引语言文档。
func (r *ProductSearchRepo) DeleteProduct(ctx context.Context, productID int64, languages []string) error {
	if r == nil || r.backend == nil {
		return errors.New("search backend is nil")
	}
	return r.backend.DeleteProduct(ctx, productID, languages)
}

// IndexExists 检查 products 索引/集合是否已创建。
func (r *ProductSearchRepo) IndexExists(ctx context.Context) (bool, error) {
	if r == nil || r.backend == nil {
		return false, errors.New("search backend is nil")
	}
	return r.backend.IndexExists(ctx)
}

// SearchProducts 执行前台全文搜索。
func (r *ProductSearchRepo) SearchProducts(
	ctx context.Context,
	query string,
	language string,
	status string,
	page int,
	pageSize int,
) (*ProductSearchResult, error) {
	if r == nil || r.backend == nil {
		return &ProductSearchResult{}, errors.New("search backend is nil")
	}
	return r.backend.SearchProducts(ctx, query, language, status, page, pageSize)
}

// ListAllProductDocRefs 扫描 products 索引/集合，返回全部文档的 (product_id, language)。
func (r *ProductSearchRepo) ListAllProductDocRefs(ctx context.Context) ([]ProductDocRef, error) {
	if r == nil || r.backend == nil {
		return nil, errors.New("search backend is nil")
	}
	return r.backend.ListAllProductDocRefs(ctx)
}

// SuggestProductNames 搜索联想：按商品名前缀匹配返回候选。
func (r *ProductSearchRepo) SuggestProductNames(
	ctx context.Context,
	query string,
	language string,
	status string,
	size int,
) ([]ProductSuggestion, error) {
	if r == nil || r.backend == nil {
		return make([]ProductSuggestion, 0), errors.New("search backend is nil")
	}
	return r.backend.SuggestProductNames(ctx, query, language, status, size)
}

func productDocID(productID, language string) string {
	return productID + "_" + language
}

func normalizeSearchPagination(page, pageSize int) (int, int) {
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > maxProductSearchPageSize {
		pageSize = maxProductSearchPageSize
	}
	if page < 0 {
		page = 0
	}
	return page, pageSize
}

func normalizeSuggestSize(size int) int {
	if size <= 0 {
		return 8
	}
	if size > 20 {
		return 20
	}
	return size
}
