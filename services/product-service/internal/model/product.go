package model

import (
	"time"

	"github.com/google/uuid"
)

// ── DB Models ─────────────────────────────────────────────────────────────────

type Category struct {
	ID          uuid.UUID  `json:"id"          db:"id"`
	TenantID    uuid.UUID  `json:"tenant_id"   db:"tenant_id"`
	ParentID    *uuid.UUID `json:"parent_id"   db:"parent_id"`
	Name        string     `json:"name"        db:"name"`
	Slug        string     `json:"slug"        db:"slug"`
	Description *string    `json:"description" db:"description"`
	ImageURL    *string    `json:"image_url"   db:"image_url"`
	IsActive    bool       `json:"is_active"   db:"is_active"`
	SortOrder   int        `json:"sort_order"  db:"sort_order"`
	CreatedAt   time.Time  `json:"created_at"  db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"  db:"updated_at"`
}

type Product struct {
	ID          uuid.UUID  `json:"id"          db:"id"`
	TenantID    uuid.UUID  `json:"tenant_id"   db:"tenant_id"`
	CategoryID  *uuid.UUID `json:"category_id" db:"category_id"`
	Name        string     `json:"name"        db:"name"`
	Slug        string     `json:"slug"        db:"slug"`
	Description *string    `json:"description" db:"description"`
	Brand       *string    `json:"brand"       db:"brand"`
	Status      string     `json:"status"      db:"status"`
	Attributes  []byte     `json:"attributes"  db:"attributes"`
	Tags        []string   `json:"tags"        db:"tags"`
	Images      []byte     `json:"images"      db:"images"`
	CreatedAt   time.Time  `json:"created_at"  db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"  db:"updated_at"`
	DeletedAt   *time.Time `json:"-"           db:"deleted_at"`
	Variants    []Variant  `json:"variants,omitempty" gorm:"foreignKey:ProductID"`
}

type Variant struct {
	ID           uuid.UUID  `json:"id"            db:"id"`
	ProductID    uuid.UUID  `json:"product_id"    db:"product_id"`
	TenantID     uuid.UUID  `json:"tenant_id"     db:"tenant_id"`
	SKU          string     `json:"sku"           db:"sku"`
	Size         *string    `json:"size"          db:"size"`
	Color        *string    `json:"color"         db:"color"`
	ColorHex     *string    `json:"color_hex"     db:"color_hex"`
	Price        float64    `json:"price"         db:"price"`
	ComparePrice *float64   `json:"compare_price" db:"compare_price"`
	CostPrice    *float64   `json:"cost_price"    db:"cost_price"`
	WeightGrams  *int       `json:"weight_grams"  db:"weight_grams"`
	IsActive     bool       `json:"is_active"     db:"is_active"`
	CreatedAt    time.Time  `json:"created_at"    db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"    db:"updated_at"`
}

// ── Requests ──────────────────────────────────────────────────────────────────

type CreateCategoryRequest struct {
	ParentID    *string `json:"parent_id"   binding:"omitempty,uuid"`
	Name        string  `json:"name"        binding:"required,min=1,max=120"`
	Slug        string  `json:"slug"        binding:"required,min=1,max=120"`
	Description *string `json:"description" binding:"omitempty"`
	ImageURL    *string `json:"image_url"   binding:"omitempty"`
	SortOrder   int     `json:"sort_order"  binding:"omitempty"`
}

type CreateProductRequest struct {
	CategoryID  *string  `json:"category_id"  binding:"omitempty,uuid"`
	Name        string   `json:"name"         binding:"required,min=1,max=255"`
	Slug        string   `json:"slug"         binding:"required,min=1,max=255"`
	Description *string  `json:"description"  binding:"omitempty"`
	Brand       *string  `json:"brand"        binding:"omitempty,max=120"`
	Status      string   `json:"status"       binding:"omitempty,oneof=draft active archived"`
	Tags        []string `json:"tags"         binding:"omitempty"`
}

type UpdateProductRequest struct {
	CategoryID  *string  `json:"category_id"  binding:"omitempty,uuid"`
	Name        *string  `json:"name"         binding:"omitempty,min=1,max=255"`
	Description *string  `json:"description"  binding:"omitempty"`
	Brand       *string  `json:"brand"        binding:"omitempty,max=120"`
	Status      *string  `json:"status"       binding:"omitempty,oneof=draft active archived"`
	Tags        []string `json:"tags"         binding:"omitempty"`
}

type CreateVariantRequest struct {
	SKU          string   `json:"sku"           binding:"required,min=1,max=100"`
	Size         *string  `json:"size"          binding:"omitempty,max=20"`
	Color        *string  `json:"color"         binding:"omitempty,max=50"`
	ColorHex     *string  `json:"color_hex"     binding:"omitempty,max=7"`
	Price        float64  `json:"price"         binding:"required,gt=0"`
	ComparePrice *float64 `json:"compare_price" binding:"omitempty,gt=0"`
	CostPrice    *float64 `json:"cost_price"    binding:"omitempty,gt=0"`
	WeightGrams  *int     `json:"weight_grams"  binding:"omitempty,gt=0"`
}

// ── Kafka event payloads ──────────────────────────────────────────────────────

type ProductEvent struct {
	EventType  string    `json:"event_type"`
	ProductID  string    `json:"product_id"`
	TenantID   string    `json:"tenant_id"`
	Name       string    `json:"name"`
	Slug       string    `json:"slug"`
	Brand      *string   `json:"brand"`
	Status     string    `json:"status"`
	Tags       []string  `json:"tags"`
	Timestamp  time.Time `json:"timestamp"`
}