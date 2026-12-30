package data

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"

	meilisearch "github.com/meilisearch/meilisearch-go"
	meilisearchCrud "github.com/tx7do/go-crud/meilisearch"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"go-wind-shop/pkg/logx"
)

const meilisearchPrimaryKey = "id"

type meilisearchProductDoc struct {
	ID               string `json:"id"`
	ProductID        string `json:"product_id"`
	Language         string `json:"language"`
	Status           string `json:"status"`
	Name             string `json:"name"`
	ShortDescription string `json:"short_description"`
	LongDescription  string `json:"long_description"`
	ImageURL         string `json:"image_url"`
}

type meilisearchProductBackend struct {
	client *meilisearchCrud.Client
	log    *logx.Helper

	mu              sync.Mutex
	settingsEnsured bool
}

func newMeilisearchProductBackend(ctx *bootstrap.Context, client *meilisearchCrud.Client) ProductSearchBackend {
	return &meilisearchProductBackend{
		client: client,
		log:    logx.New(ctx.NewLoggerHelper("product-search/meilisearch/core-service")),
	}
}

func (b *meilisearchProductBackend) Engine() string {
	return SearchEngineMeilisearch
}

// EnsureIndex 幂等创建 products 索引并配置过滤/检索/展示/分页设置。
func (b *meilisearchProductBackend) EnsureIndex(ctx context.Context) error {
	if b.client == nil {
		return errors.New("meilisearch client is nil")
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	if b.settingsEnsured {
		return nil
	}

	if err := b.client.EnsureIndex(ctx, productSearchIndexName, meilisearchPrimaryKey); err != nil {
		b.log.Errorf("ensure meilisearch index failed: %v", err)
		return err
	}

	filterable := []any{"status", "language", "product_id"}
	if err := b.client.UpdateFilterableAttributes(ctx, productSearchIndexName, filterable); err != nil {
		b.log.Errorf("update meilisearch filterableAttributes failed: %v", err)
		return err
	}

	searchable := []string{"name", "short_description", "long_description"}
	if err := b.client.UpdateSearchableAttributes(ctx, productSearchIndexName, searchable); err != nil {
		b.log.Errorf("update meilisearch searchableAttributes failed: %v", err)
		return err
	}

	displayed := []string{"id", "product_id", "language", "status", "name", "short_description", "long_description", "image_url"}
	if err := b.client.UpdateDisplayedAttributes(ctx, productSearchIndexName, displayed); err != nil {
		b.log.Errorf("update meilisearch displayedAttributes failed: %v", err)
		return err
	}

	if err := b.client.UpdatePaginationMaxTotalHits(ctx, productSearchIndexName, int64(maxProductSearchResultFrom)); err != nil {
		b.log.Errorf("update meilisearch pagination maxTotalHits failed: %v", err)
		return err
	}

	b.settingsEnsured = true
	b.log.Infof("meilisearch index %s ensured with settings", productSearchIndexName)
	return nil
}

func (b *meilisearchProductBackend) IndexProduct(ctx context.Context, doc *ProductDocument) error {
	if b.client == nil {
		return errors.New("meilisearch client is nil")
	}
	if doc == nil {
		return errors.New("nil product document")
	}
	if doc.ProductID == "" || doc.Language == "" {
		return errors.New("product document missing mandatory field (product_id/language)")
	}

	mDoc := meilisearchProductDoc{
		ID:               productDocID(doc.ProductID, doc.Language),
		ProductID:        doc.ProductID,
		Language:         doc.Language,
		Status:           doc.Status,
		Name:             doc.Name,
		ShortDescription: doc.ShortDescription,
		LongDescription:  doc.LongDescription,
		ImageURL:         doc.ImageURL,
	}

	pk := meilisearchPrimaryKey
	info, err := b.client.AddDocuments(ctx, productSearchIndexName, []meilisearchProductDoc{mDoc}, &meilisearch.DocumentOptions{
		PrimaryKey: &pk,
	})
	if err != nil {
		b.log.Errorf("index product document in meilisearch failed (product_id=%s lang=%s): %v", doc.ProductID, doc.Language, err)
		return err
	}
	if info != nil {
		if _, err := b.client.WaitForTask(ctx, info.TaskUID); err != nil {
			b.log.Errorf("wait meilisearch index task failed (product_id=%s lang=%s): %v", doc.ProductID, doc.Language, err)
			return err
		}
	}
	return nil
}

func (b *meilisearchProductBackend) DeleteProduct(ctx context.Context, productID int64, languages []string) error {
	if b.client == nil {
		return errors.New("meilisearch client is nil")
	}
	if productID == 0 {
		return errors.New("delete product requires non-zero productID")
	}

	pidStr := strconv.FormatInt(productID, 10)
	ids := make([]string, 0, len(languages))
	for _, lang := range languages {
		if lang == "" {
			continue
		}
		ids = append(ids, productDocID(pidStr, lang))
	}
	if len(ids) == 0 {
		return nil
	}

	info, err := b.client.DeleteDocuments(ctx, productSearchIndexName, ids)
	if err != nil {
		b.log.Errorf("delete product documents in meilisearch failed (product_id=%s): %v", pidStr, err)
		return err
	}
	if info != nil {
		if _, err := b.client.WaitForTask(ctx, info.TaskUID); err != nil {
			b.log.Errorf("wait meilisearch delete task failed (product_id=%s): %v", pidStr, err)
			return err
		}
	}

	b.log.Infof("deleted Meilisearch documents for product_id=%s (%d languages)", pidStr, len(ids))
	return nil
}

func (b *meilisearchProductBackend) IndexExists(ctx context.Context) (bool, error) {
	if b.client == nil {
		return false, errors.New("meilisearch client is nil")
	}
	exists, err := b.client.IndexExists(ctx, productSearchIndexName)
	if err == nil && !exists {
		b.mu.Lock()
		b.settingsEnsured = false
		b.mu.Unlock()
	}
	return exists, err
}

func (b *meilisearchProductBackend) ensureProductsIndex(ctx context.Context) (bool, error) {
	exists, err := b.IndexExists(ctx)
	if err != nil {
		return false, err
	}
	if exists {
		return true, nil
	}
	if err := b.EnsureIndex(ctx); err != nil {
		return false, err
	}
	return false, nil
}

func (b *meilisearchProductBackend) SearchProducts(
	ctx context.Context,
	query string,
	language string,
	status string,
	page int,
	pageSize int,
) (*ProductSearchResult, error) {
	result := &ProductSearchResult{}

	if b.client == nil {
		return result, errors.New("meilisearch client is nil")
	}
	if language == "" || status == "" || query == "" {
		return result, nil
	}

	page, pageSize = normalizeSearchPagination(page, pageSize)

	indexed, err := b.ensureProductsIndex(ctx)
	if err != nil {
		b.log.Errorf("check meilisearch products index failed: %v", err)
		return result, err
	}
	if !indexed {
		return result, nil
	}

	hitsPerPage := int64(pageSize)
	req := &meilisearch.SearchRequest{
		Query:                query,
		Filter:               buildMeilisearchFilter(status, language),
		AttributesToRetrieve: []string{"product_id", "language", "name", "image_url"},
		Page:                 int64(page + 1), // Meilisearch Page 从 1 开始
		HitsPerPage:          &hitsPerPage,
		ShowRankingScore:     true,
	}

	resp, err := b.client.Search(ctx, productSearchIndexName, req)
	if err != nil {
		b.log.Errorf("meilisearch search failed: %v", err)
		return result, err
	}

	result.Total = int(resp.TotalHits)
	result.Hits = make([]ProductSearchHit, 0, len(resp.Hits))

	for _, hit := range resp.Hits {
		var src struct {
			ProductID    string  `json:"product_id"`
			Language     string  `json:"language"`
			Name         string  `json:"name"`
			ImageURL     string  `json:"image_url"`
			RankingScore float64 `json:"_rankingScore"`
		}
		if err := decodeMeilisearchHit(hit, &src); err != nil {
			b.log.Warnf("decode meilisearch hit failed: %v", err)
			continue
		}
		result.Hits = append(result.Hits, ProductSearchHit{
			ProductID: src.ProductID,
			Language:  src.Language,
			Name:      src.Name,
			ImageURL:  src.ImageURL,
			Score:     src.RankingScore,
		})
	}

	return result, nil
}

func (b *meilisearchProductBackend) ListAllProductDocRefs(ctx context.Context) ([]ProductDocRef, error) {
	if b.client == nil {
		return nil, errors.New("meilisearch client is nil")
	}

	var resp meilisearch.DocumentsResult
	err := b.client.GetDocuments(ctx, productSearchIndexName, &meilisearch.DocumentsQuery{
		Fields: []string{"product_id", "language"},
		Limit:  int64(maxProductSearchResultFrom),
	}, &resp)
	if err != nil {
		b.log.Errorf("scan all meilisearch product docs failed: %v", err)
		return nil, err
	}

	if resp.Total > int64(maxProductSearchResultFrom) {
		b.log.Warnf("products index has %d docs, scan capped at %d, orphan cleanup partial this round",
			resp.Total, maxProductSearchResultFrom)
	}

	refs := make([]ProductDocRef, 0, len(resp.Results))
	for _, hit := range resp.Results {
		var src struct {
			ProductID string `json:"product_id"`
			Language  string `json:"language"`
		}
		if err := decodeMeilisearchHit(hit, &src); err != nil {
			b.log.Warnf("decode meilisearch doc ref failed: %v", err)
			continue
		}
		refs = append(refs, ProductDocRef{ProductID: src.ProductID, Language: src.Language})
	}
	return refs, nil
}

func (b *meilisearchProductBackend) SuggestProductNames(
	ctx context.Context,
	query string,
	language string,
	status string,
	size int,
) ([]ProductSuggestion, error) {
	size = normalizeSuggestSize(size)
	suggestions := make([]ProductSuggestion, 0, size)

	if b.client == nil {
		return suggestions, errors.New("meilisearch client is nil")
	}
	if language == "" || status == "" || query == "" {
		return suggestions, nil
	}

	indexed, err := b.ensureProductsIndex(ctx)
	if err != nil {
		b.log.Errorf("check meilisearch products index failed: %v", err)
		return suggestions, err
	}
	if !indexed {
		return suggestions, nil
	}

	req := &meilisearch.SearchRequest{
		Query:                query,
		Filter:               buildMeilisearchFilter(status, language),
		AttributesToSearchOn: []string{"name"},
		AttributesToRetrieve: []string{"product_id", "name", "image_url"},
		Limit:                int64(size),
	}

	resp, err := b.client.Search(ctx, productSearchIndexName, req)
	if err != nil {
		b.log.Errorf("meilisearch suggest search failed: %v", err)
		return suggestions, err
	}

	for _, hit := range resp.Hits {
		var src struct {
			ProductID string `json:"product_id"`
			Name      string `json:"name"`
			ImageURL  string `json:"image_url"`
		}
		if err := decodeMeilisearchHit(hit, &src); err != nil {
			b.log.Warnf("decode meilisearch suggest hit failed: %v", err)
			continue
		}
		pid, pErr := strconv.ParseInt(src.ProductID, 10, 64)
		if pErr != nil {
			b.log.Warnf("parse suggest product_id [%s] failed: %v", src.ProductID, pErr)
			continue
		}
		suggestions = append(suggestions, ProductSuggestion{
			ProductId: pid,
			Name:      src.Name,
			ImageUrl:  src.ImageURL,
		})
	}

	return suggestions, nil
}

func buildMeilisearchFilter(status, language string) string {
	return `status = "` + escapeMeilisearchValue(status) + `" AND language = "` + escapeMeilisearchValue(language) + `"`
}

func escapeMeilisearchValue(v string) string {
	v = strings.ReplaceAll(v, `\`, `\\`)
	v = strings.ReplaceAll(v, `"`, `\"`)
	return v
}

func decodeMeilisearchHit(hit meilisearch.Hit, out any) error {
	raw, err := json.Marshal(hit)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}
