package model

import "github.com/google/uuid"

// Product document indexed in Elasticsearch
type ProductDocument struct {
	ID          string   `json:"id"`
	TenantID    string   `json:"tenant_id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Brand       string   `json:"brand"`
	Category    string   `json:"category"`
	Tags        []string `json:"tags"`
	Price       float64  `json:"price"`
	SalePrice   float64  `json:"sale_price"`
	Currency    string   `json:"currency"`
	InStock     bool     `json:"in_stock"`
	Rating      float64  `json:"rating"`
	ReviewCount int      `json:"review_count"`
	ImageURL    string   `json:"image_url"`
	IsActive    bool     `json:"is_active"`
	CreatedAt   string   `json:"created_at"`
}

// Search request
type SearchRequest struct {
	Query      string   `json:"query"       form:"q"`
	Category   string   `json:"category"    form:"category"`
	Brand      string   `json:"brand"       form:"brand"`
	MinPrice   float64  `json:"min_price"   form:"min_price"`
	MaxPrice   float64  `json:"max_price"   form:"max_price"`
	InStock    *bool    `json:"in_stock"    form:"in_stock"`
	SortBy     string   `json:"sort_by"     form:"sort_by"`    // relevance, price_asc, price_desc, rating, newest
	Tags       []string `json:"tags"        form:"tags"`
	Limit      int      `json:"limit"       form:"limit"`
	Offset     int      `json:"offset"      form:"offset"`
}

// Suggest request
type SuggestRequest struct {
	Query    string `form:"q"    binding:"required"`
	Size     int    `form:"size"`
}

// Index/update request
type IndexProductRequest struct {
	ID          string   `json:"id"           binding:"required"`
	Name        string   `json:"name"         binding:"required"`
	Description string   `json:"description"  binding:"omitempty"`
	Brand       string   `json:"brand"        binding:"omitempty"`
	Category    string   `json:"category"     binding:"omitempty"`
	Tags        []string `json:"tags"         binding:"omitempty"`
	Price       float64  `json:"price"        binding:"omitempty"`
	SalePrice   float64  `json:"sale_price"   binding:"omitempty"`
	Currency    string   `json:"currency"     binding:"omitempty"`
	InStock     bool     `json:"in_stock"`
	Rating      float64  `json:"rating"       binding:"omitempty"`
	ReviewCount int      `json:"review_count" binding:"omitempty"`
	ImageURL    string   `json:"image_url"    binding:"omitempty"`
}

// Search response
type SearchResponse struct {
	Total    int64             `json:"total"`
	Hits     []ProductDocument `json:"hits"`
	Limit    int               `json:"limit"`
	Offset   int               `json:"offset"`
	Took     int               `json:"took_ms"`
}

// Suggest response
type SuggestResponse struct {
	Suggestions []Suggestion `json:"suggestions"`
}

type Suggestion struct {
	Text     string  `json:"text"`
	Score    float64 `json:"score"`
	Category string  `json:"category"`
}

// Index name helper
func IndexName(tenantID uuid.UUID) string {
	return "products_" + tenantID.String()
}
