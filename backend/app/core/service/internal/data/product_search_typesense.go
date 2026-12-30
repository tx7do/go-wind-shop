package data

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"

	typesenseCrud "github.com/tx7do/go-crud/typesense"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	api "github.com/typesense/typesense-go/v4/typesense/api"
	"go-wind-shop/pkg/logx"
)

const typesenseMaxPerPage = 250

type typesenseProductDoc struct {
	ID               string `json:"id"`
	ProductID        string `json:"product_id"`
	Language         string `json:"language"`
	Status           string `json:"status"`
	Name             string `json:"name"`
	ShortDescription string `json:"short_description"`
	LongDescription  string `json:"long_description"`
	ImageURL         string `json:"image_url"`
}

type typesenseProductBackend struct {
	client *typesenseCrud.Client
	log    *logx.Helper

	mu            sync.Mutex
	schemaEnsured bool
}

func newTypesenseProductBackend(ctx *bootstrap.Context, client *typesenseCrud.Client) ProductSearchBackend {
	return &typesenseProductBackend{
		client: client,
		log:    logx.New(ctx.NewLoggerHelper("product-search/typesense/core-service")),
	}
}

func (b *typesenseProductBackend) Engine() string {
	return SearchEngineTypesense
}

// EnsureIndex 幂等创建 products 集合 schema。
func (b *typesenseProductBackend) EnsureIndex(ctx context.Context) error {
	if b.client == nil {
		return errors.New("typesense client is nil")
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	if b.schemaEnsured {
		return nil
	}

	schema := &typesenseCrud.CollectionSchema{
		Name: productSearchIndexName,
		Fields: []*typesenseCrud.Field{
			typesenseCrud.NewField("product_id", typesenseCrud.FieldTypeString).Facet(),
			typesenseCrud.NewField("language", typesenseCrud.FieldTypeString).Facet(),
			typesenseCrud.NewField("status", typesenseCrud.FieldTypeString).Facet(),
			typesenseCrud.NewField("name", typesenseCrud.FieldTypeString),
			typesenseCrud.NewField("short_description", typesenseCrud.FieldTypeString).Optional(),
			typesenseCrud.NewField("long_description", typesenseCrud.FieldTypeString).Optional(),
			typesenseCrud.NewField("image_url", typesenseCrud.FieldTypeString).Optional().NoIndex(),
		},
	}

	if err := b.client.EnsureCollection(ctx, schema); err != nil {
		b.log.Errorf("ensure typesense collection failed: %v", err)
		return err
	}

	b.schemaEnsured = true
	b.log.Infof("typesense collection %s ensured", productSearchIndexName)
	return nil
}

func (b *typesenseProductBackend) IndexProduct(ctx context.Context, doc *ProductDocument) error {
	if b.client == nil {
		return errors.New("typesense client is nil")
	}
	if doc == nil {
		return errors.New("nil product document")
	}
	if doc.ProductID == "" || doc.Language == "" {
		return errors.New("product document missing mandatory field (product_id/language)")
	}

	tDoc := typesenseProductDoc{
		ID:               productDocID(doc.ProductID, doc.Language),
		ProductID:        doc.ProductID,
		Language:         doc.Language,
		Status:           doc.Status,
		Name:             doc.Name,
		ShortDescription: doc.ShortDescription,
		LongDescription:  doc.LongDescription,
		ImageURL:         doc.ImageURL,
	}

	if _, err := b.client.UpsertDocument(ctx, productSearchIndexName, tDoc); err != nil {
		b.log.Errorf("index product document in typesense failed (product_id=%s lang=%s): %v", doc.ProductID, doc.Language, err)
		return err
	}
	return nil
}

func (b *typesenseProductBackend) DeleteProduct(ctx context.Context, productID int64, languages []string) error {
	if b.client == nil {
		return errors.New("typesense client is nil")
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
			if errors.Is(err, typesenseCrud.ErrDocumentNotFound) {
				continue
			}
			b.log.Errorf("delete product document in typesense failed (product_id=%s lang=%s): %v", pidStr, lang, err)
		}
	}

	b.log.Infof("deleted Typesense documents for product_id=%s (%d languages)", pidStr, len(languages))
	return nil
}

func (b *typesenseProductBackend) IndexExists(ctx context.Context) (bool, error) {
	if b.client == nil {
		return false, errors.New("typesense client is nil")
	}
	exists, err := b.client.HasCollection(ctx, productSearchIndexName)
	if err == nil && !exists {
		b.mu.Lock()
		b.schemaEnsured = false
		b.mu.Unlock()
	}
	return exists, err
}

func (b *typesenseProductBackend) ensureProductsIndex(ctx context.Context) (bool, error) {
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

func (b *typesenseProductBackend) SearchProducts(
	ctx context.Context,
	query string,
	language string,
	status string,
	page int,
	pageSize int,
) (*ProductSearchResult, error) {
	result := &ProductSearchResult{}

	if b.client == nil {
		return result, errors.New("typesense client is nil")
	}
	if language == "" || status == "" || query == "" {
		return result, nil
	}

	page, pageSize = normalizeSearchPagination(page, pageSize)

	indexed, err := b.ensureProductsIndex(ctx)
	if err != nil {
		b.log.Errorf("check typesense products collection failed: %v", err)
		return result, err
	}
	if !indexed {
		return result, nil
	}

	queryBy := "name,short_description,long_description"
	filterBy := buildTypesenseFilter(status, language)
	includeFields := "product_id,language,name,image_url"
	pageNum := page + 1 // Typesense Page 从 1 开始

	params := &api.SearchCollectionParams{
		Q:             &query,
		QueryBy:       &queryBy,
		FilterBy:      &filterBy,
		IncludeFields: &includeFields,
		Page:          &pageNum,
		PerPage:       &pageSize,
	}

	resp, err := b.client.Search(ctx, productSearchIndexName, params)
	if err != nil {
		b.log.Errorf("typesense search failed: %v", err)
		return result, err
	}

	if resp.Found != nil {
		result.Total = *resp.Found
	}
	if resp.Hits == nil {
		return result, nil
	}

	result.Hits = make([]ProductSearchHit, 0, len(*resp.Hits))
	for _, hit := range *resp.Hits {
		if hit.Document == nil {
			continue
		}
		var src struct {
			ProductID string `json:"product_id"`
			Language  string `json:"language"`
			Name      string `json:"name"`
			ImageURL  string `json:"image_url"`
		}
		if err := decodeTypesenseDoc(*hit.Document, &src); err != nil {
			b.log.Warnf("decode typesense search hit failed: %v", err)
			continue
		}
		var score float64
		if hit.TextMatch != nil {
			score = float64(*hit.TextMatch)
		}
		result.Hits = append(result.Hits, ProductSearchHit{
			ProductID: src.ProductID,
			Language:  src.Language,
			Name:      src.Name,
			ImageURL:  src.ImageURL,
			Score:     score,
		})
	}

	return result, nil
}

func (b *typesenseProductBackend) ListAllProductDocRefs(ctx context.Context) ([]ProductDocRef, error) {
	if b.client == nil {
		return nil, errors.New("typesense client is nil")
	}

	matchAll := "*"
	includeFields := "product_id,language"
	perPage := typesenseMaxPerPage
	refs := make([]ProductDocRef, 0)

	for pageNum := 1; len(refs) < maxProductSearchResultFrom; pageNum++ {
		params := &api.SearchCollectionParams{
			Q:             &matchAll,
			IncludeFields: &includeFields,
			Page:          &pageNum,
			PerPage:       &perPage,
		}
		resp, err := b.client.Search(ctx, productSearchIndexName, params)
		if err != nil {
			b.log.Errorf("scan all typesense product docs failed (page=%d): %v", pageNum, err)
			return nil, err
		}
		if resp.Hits == nil || len(*resp.Hits) == 0 {
			break
		}
		for _, hit := range *resp.Hits {
			if hit.Document == nil {
				continue
			}
			var src struct {
				ProductID string `json:"product_id"`
				Language  string `json:"language"`
			}
			if err := decodeTypesenseDoc(*hit.Document, &src); err != nil {
				b.log.Warnf("decode typesense doc ref failed: %v", err)
				continue
			}
			refs = append(refs, ProductDocRef{ProductID: src.ProductID, Language: src.Language})
		}
		if resp.Found != nil && len(refs) >= *resp.Found {
			break
		}
		if len(*resp.Hits) < perPage {
			break
		}
	}

	if len(refs) > maxProductSearchResultFrom {
		b.log.Warnf("products collection scan capped at %d, orphan cleanup partial this round",
			maxProductSearchResultFrom)
		refs = refs[:maxProductSearchResultFrom]
	}

	return refs, nil
}

func (b *typesenseProductBackend) SuggestProductNames(
	ctx context.Context,
	query string,
	language string,
	status string,
	size int,
) ([]ProductSuggestion, error) {
	size = normalizeSuggestSize(size)
	suggestions := make([]ProductSuggestion, 0, size)

	if b.client == nil {
		return suggestions, errors.New("typesense client is nil")
	}
	if language == "" || status == "" || query == "" {
		return suggestions, nil
	}

	indexed, err := b.ensureProductsIndex(ctx)
	if err != nil {
		b.log.Errorf("check typesense products collection failed: %v", err)
		return suggestions, err
	}
	if !indexed {
		return suggestions, nil
	}

	queryBy := "name"
	filterBy := buildTypesenseFilter(status, language)
	includeFields := "product_id,name,image_url"
	prefix := "true"

	params := &api.SearchCollectionParams{
		Q:             &query,
		QueryBy:       &queryBy,
		FilterBy:      &filterBy,
		IncludeFields: &includeFields,
		PerPage:       &size,
		Prefix:        &prefix,
	}

	resp, err := b.client.Search(ctx, productSearchIndexName, params)
	if err != nil {
		b.log.Errorf("typesense suggest search failed: %v", err)
		return suggestions, err
	}
	if resp.Hits == nil {
		return suggestions, nil
	}

	for _, hit := range *resp.Hits {
		if hit.Document == nil {
			continue
		}
		var src struct {
			ProductID string `json:"product_id"`
			Name      string `json:"name"`
			ImageURL  string `json:"image_url"`
		}
		if err := decodeTypesenseDoc(*hit.Document, &src); err != nil {
			b.log.Warnf("decode typesense suggest hit failed: %v", err)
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

func buildTypesenseFilter(status, language string) string {
	return "status:=" + escapeTypesenseValue(status) + " && language:=" + escapeTypesenseValue(language)
}

func escapeTypesenseValue(v string) string {
	return "`" + strings.ReplaceAll(v, "`", "\\`") + "`"
}

func decodeTypesenseDoc(doc map[string]any, out any) error {
	raw, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}
