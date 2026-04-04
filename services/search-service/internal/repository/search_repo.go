package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/fashion-platform/search-service/internal/model"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SearchRepository interface {
	EnsureIndex(ctx context.Context, tenantID uuid.UUID) error
	IndexProduct(ctx context.Context, tenantID uuid.UUID, doc *model.ProductDocument) error
	DeleteProduct(ctx context.Context, tenantID uuid.UUID, productID string) error
	Search(ctx context.Context, tenantID uuid.UUID, req *model.SearchRequest) (*model.SearchResponse, error)
	Suggest(ctx context.Context, tenantID uuid.UUID, req *model.SuggestRequest) (*model.SuggestResponse, error)
}

type searchRepo struct {
	es  *elasticsearch.Client
	log *zap.Logger
}

func NewSearchRepository(es *elasticsearch.Client, log *zap.Logger) SearchRepository {
	return &searchRepo{es: es, log: log}
}

func (r *searchRepo) EnsureIndex(ctx context.Context, tenantID uuid.UUID) error {
	index := model.IndexName(tenantID)
	res, err := r.es.Indices.Exists([]string{index})
	if err != nil {
		return fmt.Errorf("SearchRepo.EnsureIndex exists: %w", err)
	}
	if res.StatusCode == 200 {
		return nil
	}

	mapping := `{
		"settings": {
			"number_of_shards": 1,
			"number_of_replicas": 0,
			"analysis": {
				"analyzer": {
					"product_analyzer": {
						"type": "custom",
						"tokenizer": "standard",
						"filter": ["lowercase", "asciifolding"]
					}
				}
			}
		},
		"mappings": {
			"properties": {
				"id":           { "type": "keyword" },
				"tenant_id":    { "type": "keyword" },
				"name":         { "type": "text", "analyzer": "product_analyzer", "fields": { "keyword": { "type": "keyword" } } },
				"description":  { "type": "text", "analyzer": "product_analyzer" },
				"brand":        { "type": "keyword" },
				"category":     { "type": "keyword" },
				"tags":         { "type": "keyword" },
				"price":        { "type": "float" },
				"sale_price":   { "type": "float" },
				"currency":     { "type": "keyword" },
				"in_stock":     { "type": "boolean" },
				"rating":       { "type": "float" },
				"review_count": { "type": "integer" },
				"image_url":    { "type": "keyword", "index": false },
				"is_active":    { "type": "boolean" },
				"created_at":   { "type": "date" }
			}
		}
	}`

	res2, err := r.es.Indices.Create(index, r.es.Indices.Create.WithBody(strings.NewReader(mapping)))
	if err != nil {
		return fmt.Errorf("SearchRepo.EnsureIndex create: %w", err)
	}
	defer res2.Body.Close()
	if res2.IsError() {
		body, _ := io.ReadAll(res2.Body)
		return fmt.Errorf("SearchRepo.EnsureIndex: %s", string(body))
	}
	r.log.Info("es_index_created", zap.String("index", index))
	return nil
}

func (r *searchRepo) IndexProduct(ctx context.Context, tenantID uuid.UUID, doc *model.ProductDocument) error {
	index := model.IndexName(tenantID)
	doc.TenantID = tenantID.String()
	if doc.CreatedAt == "" {
		doc.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}

	body, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("SearchRepo.IndexProduct marshal: %w", err)
	}

	res, err := r.es.Index(index,
		bytes.NewReader(body),
		r.es.Index.WithDocumentID(doc.ID),
		r.es.Index.WithRefresh("true"),
	)
	if err != nil {
		return fmt.Errorf("SearchRepo.IndexProduct: %w", err)
	}
	defer res.Body.Close()
	if res.IsError() {
		b, _ := io.ReadAll(res.Body)
		return fmt.Errorf("SearchRepo.IndexProduct error: %s", string(b))
	}
	return nil
}

func (r *searchRepo) DeleteProduct(ctx context.Context, tenantID uuid.UUID, productID string) error {
	index := model.IndexName(tenantID)
	res, err := r.es.Delete(index, productID, r.es.Delete.WithRefresh("true"))
	if err != nil {
		return fmt.Errorf("SearchRepo.DeleteProduct: %w", err)
	}
	defer res.Body.Close()
	return nil
}

func (r *searchRepo) Search(ctx context.Context, tenantID uuid.UUID, req *model.SearchRequest) (*model.SearchResponse, error) {
	index := model.IndexName(tenantID)
	if req.Limit <= 0 {
		req.Limit = 20
	}

	must := []map[string]interface{}{}
	filter := []map[string]interface{}{
		{"term": map[string]interface{}{"is_active": true}},
	}

	if req.Query != "" {
		must = append(must, map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":     req.Query,
				"fields":    []string{"name^3", "description", "brand^2", "category", "tags^2"},
				"type":      "best_fields",
				"fuzziness": "AUTO",
			},
		})
	} else {
		must = append(must, map[string]interface{}{"match_all": map[string]interface{}{}})
	}

	if req.Category != "" {
		filter = append(filter, map[string]interface{}{"term": map[string]interface{}{"category": req.Category}})
	}
	if req.Brand != "" {
		filter = append(filter, map[string]interface{}{"term": map[string]interface{}{"brand": req.Brand}})
	}
	if req.InStock != nil {
		filter = append(filter, map[string]interface{}{"term": map[string]interface{}{"in_stock": *req.InStock}})
	}
	if req.MinPrice > 0 || req.MaxPrice > 0 {
		priceRange := map[string]interface{}{}
		if req.MinPrice > 0 {
			priceRange["gte"] = req.MinPrice
		}
		if req.MaxPrice > 0 {
			priceRange["lte"] = req.MaxPrice
		}
		filter = append(filter, map[string]interface{}{"range": map[string]interface{}{"price": priceRange}})
	}
	if len(req.Tags) > 0 {
		filter = append(filter, map[string]interface{}{"terms": map[string]interface{}{"tags": req.Tags}})
	}

	sort := []map[string]interface{}{}
	switch req.SortBy {
	case "price_asc":
		sort = append(sort, map[string]interface{}{"price": "asc"})
	case "price_desc":
		sort = append(sort, map[string]interface{}{"price": "desc"})
	case "rating":
		sort = append(sort, map[string]interface{}{"rating": "desc"})
	case "newest":
		sort = append(sort, map[string]interface{}{"created_at": "desc"})
	default:
		sort = append(sort, map[string]interface{}{"_score": "desc"})
	}

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must":   must,
				"filter": filter,
			},
		},
		"sort": sort,
		"from": req.Offset,
		"size": req.Limit,
	}

	body, _ := json.Marshal(query)
	res, err := r.es.Search(
		r.es.Search.WithIndex(index),
		r.es.Search.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		return nil, fmt.Errorf("SearchRepo.Search: %w", err)
	}
	defer res.Body.Close()

	var esResp struct {
		Took int `json:"took"`
		Hits struct {
			Total struct {
				Value int64 `json:"value"`
			} `json:"total"`
			Hits []struct {
				Source model.ProductDocument `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.NewDecoder(res.Body).Decode(&esResp); err != nil {
		return nil, fmt.Errorf("SearchRepo.Search decode: %w", err)
	}

	hits := make([]model.ProductDocument, 0, len(esResp.Hits.Hits))
	for _, h := range esResp.Hits.Hits {
		hits = append(hits, h.Source)
	}

	return &model.SearchResponse{
		Total:  esResp.Hits.Total.Value,
		Hits:   hits,
		Limit:  req.Limit,
		Offset: req.Offset,
		Took:   esResp.Took,
	}, nil
}

func (r *searchRepo) Suggest(ctx context.Context, tenantID uuid.UUID, req *model.SuggestRequest) (*model.SuggestResponse, error) {
	index := model.IndexName(tenantID)
	size := req.Size
	if size <= 0 {
		size = 5
	}

	// Use match_phrase_prefix on the text field for autocomplete
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": map[string]interface{}{
					"match_phrase_prefix": map[string]interface{}{
						"name": map[string]interface{}{
							"query":          req.Query,
							"max_expansions": 20,
						},
					},
				},
				"filter": []map[string]interface{}{
					{"term": map[string]interface{}{"is_active": true}},
				},
			},
		},
		"_source": []string{"name", "category", "brand"},
		"size":    size,
	}

	body, _ := json.Marshal(query)
	res, err := r.es.Search(
		r.es.Search.WithIndex(index),
		r.es.Search.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		return nil, fmt.Errorf("SearchRepo.Suggest: %w", err)
	}
	defer res.Body.Close()

	var esResp struct {
		Hits struct {
			Hits []struct {
				Score  float64 `json:"_score"`
				Source struct {
					Name     string `json:"name"`
					Category string `json:"category"`
					Brand    string `json:"brand"`
				} `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.NewDecoder(res.Body).Decode(&esResp); err != nil {
		return nil, fmt.Errorf("SearchRepo.Suggest decode: %w", err)
	}

	suggestions := make([]model.Suggestion, 0)
	seen := map[string]bool{}
	for _, h := range esResp.Hits.Hits {
		if !seen[h.Source.Name] {
			suggestions = append(suggestions, model.Suggestion{
				Text:     h.Source.Name,
				Score:    h.Score,
				Category: h.Source.Category,
			})
			seen[h.Source.Name] = true
		}
	}

	return &model.SuggestResponse{Suggestions: suggestions}, nil
}
