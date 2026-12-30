package data

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	opensearchCrud "github.com/tx7do/go-crud/opensearch"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"go-wind-shop/pkg/logx"
)

type openSearchProductBackend struct {
	client *opensearchCrud.Client
	log    *logx.Helper
}

func newOpenSearchProductBackend(ctx *bootstrap.Context, client *opensearchCrud.Client) ProductSearchBackend {
	return &openSearchProductBackend{
		client: client,
		log:    logx.New(ctx.NewLoggerHelper("product-search/opensearch/core-service")),
	}
}

func (b *openSearchProductBackend) Engine() string {
	return SearchEngineOpenSearch
}

// EnsureIndex 幂等创建 products 索引模板。
// 模板绑定 smartcn 分词器到 name/short_description/long_description，
// 并定义 keyword 字段（product_id/language/status）。
func (b *openSearchProductBackend) EnsureIndex(ctx context.Context) error {
	if b.client == nil {
		return errors.New("opensearch client is nil")
	}

	properties := map[string]any{
		"product_id":        map[string]any{"type": "keyword"},
		"language":          map[string]any{"type": "keyword"},
		"status":            map[string]any{"type": "keyword"},
		"name":              map[string]any{"type": "text", "analyzer": "smartcn"},
		"short_description": map[string]any{"type": "text", "analyzer": "smartcn"},
		"long_description":  map[string]any{"type": "text", "analyzer": "smartcn"},
		"image_url":         map[string]any{"type": "keyword"},
	}

	templateBody := map[string]any{
		"index_patterns": []string{productSearchIndexName},
		"priority":       productSearchTemplatePrio,
		"template": map[string]any{
			"mappings": map[string]any{
				"dynamic":    false,
				"properties": properties,
			},
		},
	}

	bodyBytes, err := json.Marshal(templateBody)
	if err != nil {
		b.log.Errorf("marshal index template body failed: %v", err)
		return err
	}

	if err := b.client.CreateIndexTemplate(ctx, productSearchTemplateName, string(bodyBytes)); err != nil {
		b.log.Errorf("create index template failed: %v", err)
		return err
	}

	b.log.Infof("index template %s ensured for index %s", productSearchTemplateName, productSearchIndexName)
	return nil
}

func (b *openSearchProductBackend) IndexProduct(ctx context.Context, doc *ProductDocument) error {
	if b.client == nil {
		return errors.New("opensearch client is nil")
	}
	if doc == nil {
		return errors.New("nil product document")
	}
	if doc.ProductID == "" || doc.Language == "" {
		return errors.New("product document missing mandatory field (product_id/language)")
	}

	docID := productDocID(doc.ProductID, doc.Language)
	if err := b.client.InsertDocument(ctx, productSearchIndexName, docID, doc); err != nil {
		b.log.Errorf("index product document failed (product_id=%s lang=%s): %v", doc.ProductID, doc.Language, err)
		return err
	}
	return nil
}

func (b *openSearchProductBackend) DeleteProduct(ctx context.Context, productID int64, languages []string) error {
	if b.client == nil {
		return errors.New("opensearch client is nil")
	}
	if productID == 0 {
		return errors.New("delete product requires non-zero productID")
	}

	pidStr := strconv.FormatInt(productID, 10)
	for _, lang := range languages {
		if lang == "" {
			continue
		}
		docID := productDocID(pidStr, lang)
		if err := b.client.DeleteDocument(ctx, productSearchIndexName, docID); err != nil {
			b.log.Errorf("delete product document failed (product_id=%s lang=%s): %v", pidStr, lang, err)
		}
	}

	b.log.Infof("deleted OpenSearch documents for product_id=%s (%d languages)", pidStr, len(languages))
	return nil
}

func (b *openSearchProductBackend) IndexExists(ctx context.Context) (bool, error) {
	if b.client == nil {
		return false, errors.New("opensearch client is nil")
	}
	return b.client.IndexExists(ctx, productSearchIndexName)
}

func (b *openSearchProductBackend) ensureProductsIndex(ctx context.Context) (bool, error) {
	if b.client == nil {
		return false, errors.New("opensearch client is nil")
	}
	exists, err := b.client.IndexExists(ctx, productSearchIndexName)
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

func (b *openSearchProductBackend) SearchProducts(
	ctx context.Context,
	query string,
	language string,
	status string,
	page int,
	pageSize int,
) (*ProductSearchResult, error) {
	result := &ProductSearchResult{}

	if b.client == nil {
		return result, errors.New("opensearch client is nil")
	}
	if language == "" || status == "" || query == "" {
		return result, nil
	}

	page, pageSize = normalizeSearchPagination(page, pageSize)
	from := page * pageSize
	if from > maxProductSearchResultFrom {
		from = maxProductSearchResultFrom
	}

	indexed, err := b.ensureProductsIndex(ctx)
	if err != nil {
		b.log.Errorf("check products index failed: %v", err)
		return result, err
	}
	if !indexed {
		return result, nil
	}

	dsl := map[string]any{
		"bool": map[string]any{
			"filter": []any{
				map[string]any{"term": map[string]any{"status": status}},
				map[string]any{"term": map[string]any{"language": language}},
			},
			"must": []any{
				map[string]any{
					"multi_match": map[string]any{
						"query":  query,
						"fields": []string{"name", "short_description", "long_description"},
					},
				},
			},
		},
	}

	sourceFields := []string{"product_id", "language", "name", "image_url"}

	searchResult, err := b.client.SearchWithHighlight(
		ctx,
		productSearchIndexName,
		dsl,
		nil,
		sourceFields,
		nil,
		from,
		pageSize,
	)
	if err != nil {
		b.log.Errorf("search failed: %v", err)
		return result, err
	}

	hits := searchResult.Hits.Hits
	result.Total = searchResult.Hits.Total.Value
	result.Hits = make([]ProductSearchHit, 0, len(hits))

	for _, hit := range hits {
		var src struct {
			ProductID string `json:"product_id"`
			Language  string `json:"language"`
			Name      string `json:"name"`
			ImageURL  string `json:"image_url"`
		}
		if err := json.Unmarshal(hit.Source, &src); err != nil {
			b.log.Warnf("unmarshal search hit source failed: %v", err)
			continue
		}
		result.Hits = append(result.Hits, ProductSearchHit{
			ProductID: src.ProductID,
			Language:  src.Language,
			Name:      src.Name,
			ImageURL:  src.ImageURL,
			Score:     float64(hit.Score),
		})
	}

	return result, nil
}

func (b *openSearchProductBackend) ListAllProductDocRefs(ctx context.Context) ([]ProductDocRef, error) {
	if b.client == nil {
		return nil, errors.New("opensearch client is nil")
	}

	dsl := map[string]any{"match_all": map[string]any{}}
	searchResult, err := b.client.SearchWithHighlight(
		ctx,
		productSearchIndexName,
		dsl,
		nil,
		[]string{"product_id", "language"},
		nil,
		0,
		maxProductSearchResultFrom,
	)
	if err != nil {
		b.log.Errorf("scan all product docs failed: %v", err)
		return nil, err
	}

	if total := searchResult.Hits.Total.Value; total > maxProductSearchResultFrom {
		b.log.Warnf("products index has %d docs, scan capped at %d, orphan cleanup partial this round",
			total, maxProductSearchResultFrom)
	}

	refs := make([]ProductDocRef, 0, len(searchResult.Hits.Hits))
	for _, hit := range searchResult.Hits.Hits {
		var src struct {
			ProductID string `json:"product_id"`
			Language  string `json:"language"`
		}
		if err := json.Unmarshal(hit.Source, &src); err != nil {
			b.log.Warnf("unmarshal product doc ref failed: %v", err)
			continue
		}
		refs = append(refs, ProductDocRef{ProductID: src.ProductID, Language: src.Language})
	}
	return refs, nil
}

func (b *openSearchProductBackend) SuggestProductNames(
	ctx context.Context,
	query string,
	language string,
	status string,
	size int,
) ([]ProductSuggestion, error) {
	size = normalizeSuggestSize(size)
	suggestions := make([]ProductSuggestion, 0, size)

	if b.client == nil {
		return suggestions, errors.New("opensearch client is nil")
	}
	if language == "" || status == "" || query == "" {
		return suggestions, nil
	}

	indexed, err := b.ensureProductsIndex(ctx)
	if err != nil {
		b.log.Errorf("check products index failed: %v", err)
		return suggestions, err
	}
	if !indexed {
		return suggestions, nil
	}

	dsl := map[string]any{
		"bool": map[string]any{
			"filter": []any{
				map[string]any{"term": map[string]any{"status": status}},
				map[string]any{"term": map[string]any{"language": language}},
			},
			"must": []any{
				map[string]any{
					"match_phrase_prefix": map[string]any{
						"name": map[string]any{"query": query},
					},
				},
			},
		},
	}

	sourceFields := []string{"product_id", "name", "image_url"}

	searchResult, err := b.client.SearchWithHighlight(
		ctx,
		productSearchIndexName,
		dsl,
		nil,
		sourceFields,
		nil,
		0,
		size,
	)
	if err != nil {
		b.log.Errorf("suggest search failed: %v", err)
		return suggestions, err
	}

	for _, hit := range searchResult.Hits.Hits {
		var src struct {
			ProductID string `json:"product_id"`
			Name      string `json:"name"`
			ImageURL  string `json:"image_url"`
		}
		if err := json.Unmarshal(hit.Source, &src); err != nil {
			b.log.Warnf("unmarshal suggest hit failed: %v", err)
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
