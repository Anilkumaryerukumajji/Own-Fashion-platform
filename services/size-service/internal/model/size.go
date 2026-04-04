package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	SizeSystemIN   = "IN"
	SizeSystemUS   = "US"
	SizeSystemEU   = "EU"
	SizeSystemUK   = "UK"
	SizeSystemFree = "FREE"
)

const (
	CategoryTop       = "top"
	CategoryBottom    = "bottom"
	CategoryFootwear  = "footwear"
	CategoryAccessory = "accessory"
)

type SizeChart struct {
	ID           uuid.UUID `json:"id"            db:"id"`
	TenantID     uuid.UUID `json:"tenant_id"     db:"tenant_id"`
	Name         string    `json:"name"          db:"name"`
	CategoryType string    `json:"category_type" db:"category_type"`
	SizeSystem   string    `json:"size_system"   db:"size_system"`
	Description  string    `json:"description"   db:"description"`
	IsActive     bool      `json:"is_active"     db:"is_active"`
	CreatedAt    time.Time `json:"created_at"    db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"    db:"updated_at"`
}

type SizeEntry struct {
	ID          uuid.UUID `json:"id"            db:"id"`
	SizeChartID uuid.UUID `json:"size_chart_id" db:"size_chart_id"`
	TenantID    uuid.UUID `json:"tenant_id"     db:"tenant_id"`
	Label       string    `json:"label"         db:"label"`
	SortOrder   int       `json:"sort_order"    db:"sort_order"`
	ChestMin    float64   `json:"chest_min"     db:"chest_min"`
	ChestMax    float64   `json:"chest_max"     db:"chest_max"`
	WaistMin    float64   `json:"waist_min"     db:"waist_min"`
	WaistMax    float64   `json:"waist_max"     db:"waist_max"`
	HipMin      float64   `json:"hip_min"       db:"hip_min"`
	HipMax      float64   `json:"hip_max"       db:"hip_max"`
	LengthMin   float64   `json:"length_min"    db:"length_min"`
	LengthMax   float64   `json:"length_max"    db:"length_max"`
	ShoulderMin float64   `json:"shoulder_min"  db:"shoulder_min"`
	ShoulderMax float64   `json:"shoulder_max"  db:"shoulder_max"`
	CreatedAt   time.Time `json:"created_at"    db:"created_at"`
}

type SizeRecommendation struct {
	ID          uuid.UUID `json:"id"            db:"id"`
	TenantID    uuid.UUID `json:"tenant_id"     db:"tenant_id"`
	ProductID   uuid.UUID `json:"product_id"    db:"product_id"`
	SizeChartID uuid.UUID `json:"size_chart_id" db:"size_chart_id"`
	FitType     string    `json:"fit_type"      db:"fit_type"`
	CreatedAt   time.Time `json:"created_at"    db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"    db:"updated_at"`
}

type CreateSizeChartRequest struct {
	Name         string `json:"name"          binding:"required"`
	CategoryType string `json:"category_type" binding:"required,oneof=top bottom footwear accessory"`
	SizeSystem   string `json:"size_system"   binding:"required,oneof=IN US EU UK FREE"`
	Description  string `json:"description"   binding:"omitempty"`
}

type AddSizeEntryRequest struct {
	Label       string  `json:"label"        binding:"required"`
	SortOrder   int     `json:"sort_order"   binding:"omitempty"`
	ChestMin    float64 `json:"chest_min"    binding:"omitempty"`
	ChestMax    float64 `json:"chest_max"    binding:"omitempty"`
	WaistMin    float64 `json:"waist_min"    binding:"omitempty"`
	WaistMax    float64 `json:"waist_max"    binding:"omitempty"`
	HipMin      float64 `json:"hip_min"      binding:"omitempty"`
	HipMax      float64 `json:"hip_max"      binding:"omitempty"`
	LengthMin   float64 `json:"length_min"   binding:"omitempty"`
	LengthMax   float64 `json:"length_max"   binding:"omitempty"`
	ShoulderMin float64 `json:"shoulder_min" binding:"omitempty"`
	ShoulderMax float64 `json:"shoulder_max" binding:"omitempty"`
}

type AssignChartRequest struct {
	ProductID   string `json:"product_id"    binding:"required,uuid"`
	SizeChartID string `json:"size_chart_id" binding:"required,uuid"`
	FitType     string `json:"fit_type"      binding:"required,oneof=slim regular relaxed oversized"`
}

type MeasurementInput struct {
	Chest  float64 `json:"chest"  binding:"omitempty"`
	Waist  float64 `json:"waist"  binding:"omitempty"`
	Hip    float64 `json:"hip"    binding:"omitempty"`
	Height float64 `json:"height" binding:"omitempty"`
	Weight float64 `json:"weight" binding:"omitempty"`
}

type SizeChartResponse struct {
	ID           uuid.UUID   `json:"id"`
	TenantID     uuid.UUID   `json:"tenant_id"`
	Name         string      `json:"name"`
	CategoryType string      `json:"category_type"`
	SizeSystem   string      `json:"size_system"`
	Description  string      `json:"description"`
	IsActive     bool        `json:"is_active"`
	Entries      []SizeEntry `json:"entries"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

type SizeRecommendationResponse struct {
	ProductID   uuid.UUID          `json:"product_id"`
	SizeChartID uuid.UUID          `json:"size_chart_id"`
	FitType     string             `json:"fit_type"`
	Recommended string             `json:"recommended_size"`
	AlsoFits    []string           `json:"also_fits"`
	SizeChart   *SizeChartResponse `json:"size_chart"`
}
