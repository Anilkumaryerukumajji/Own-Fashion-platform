package model

import (
	"time"

	"github.com/google/uuid"
)

type Price struct {
	ID         uuid.UUID  `json:"id"          db:"id"`
	TenantID   uuid.UUID  `json:"tenant_id"   db:"tenant_id"`
	VariantID  uuid.UUID  `json:"variant_id"  db:"variant_id"`
	BasePrice  float64    `json:"base_price"  db:"base_price"`
	SalePrice  *float64   `json:"sale_price"  db:"sale_price"`
	Currency   string     `json:"currency"    db:"currency"`
	ValidFrom  time.Time  `json:"valid_from"  db:"valid_from"`
	ValidUntil *time.Time `json:"valid_until" db:"valid_until"`
	IsActive   bool       `json:"is_active"   db:"is_active"`
	CreatedAt  time.Time  `json:"created_at"  db:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"  db:"updated_at"`
}

type Discount struct {
	ID             uuid.UUID  `json:"id"               db:"id"`
	TenantID       uuid.UUID  `json:"tenant_id"        db:"tenant_id"`
	Code           string     `json:"code"             db:"code"`
	Type           string     `json:"type"             db:"type"`
	Value          float64    `json:"value"            db:"value"`
	MinOrderAmount float64    `json:"min_order_amount" db:"min_order_amount"`
	MaxUses        int        `json:"max_uses"         db:"max_uses"`
	UsedCount      int        `json:"used_count"       db:"used_count"`
	ValidFrom      time.Time  `json:"valid_from"       db:"valid_from"`
	ValidUntil     *time.Time `json:"valid_until"      db:"valid_until"`
	IsActive       bool       `json:"is_active"        db:"is_active"`
	CreatedAt      time.Time  `json:"created_at"       db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"       db:"updated_at"`
}

type SetPriceRequest struct {
	VariantID  string   `json:"variant_id"  binding:"required,uuid"`
	BasePrice  float64  `json:"base_price"  binding:"required,min=0"`
	SalePrice  *float64 `json:"sale_price"  binding:"omitempty,min=0"`
	Currency   string   `json:"currency"    binding:"omitempty,len=3"`
	ValidFrom  string   `json:"valid_from"  binding:"omitempty"`
	ValidUntil string   `json:"valid_until" binding:"omitempty"`
}

type CreateDiscountRequest struct {
	Code           string  `json:"code"             binding:"required,min=3,max=50"`
	Type           string  `json:"type"             binding:"required,oneof=percentage fixed"`
	Value          float64 `json:"value"            binding:"required,min=0"`
	MinOrderAmount float64 `json:"min_order_amount" binding:"omitempty,min=0"`
	MaxUses        int     `json:"max_uses"         binding:"omitempty,min=0"`
	ValidFrom      string  `json:"valid_from"       binding:"omitempty"`
	ValidUntil     string  `json:"valid_until"      binding:"omitempty"`
}

type CalculatePriceRequest struct {
	VariantIDs   []string `json:"variant_ids"   binding:"required,min=1"`
	DiscountCode string   `json:"discount_code" binding:"omitempty"`
}

type ApplyDiscountRequest struct {
	Code        string  `json:"code"         binding:"required"`
	OrderAmount float64 `json:"order_amount" binding:"required,min=0"`
}

type PriceResponse struct {
	VariantID      uuid.UUID `json:"variant_id"`
	BasePrice      float64   `json:"base_price"`
	SalePrice      *float64  `json:"sale_price"`
	EffectivePrice float64   `json:"effective_price"`
	Currency       string    `json:"currency"`
	IsOnSale       bool      `json:"is_on_sale"`
}

type DiscountResponse struct {
	Code           string     `json:"code"`
	Type           string     `json:"type"`
	Value          float64    `json:"value"`
	MinOrderAmount float64    `json:"min_order_amount"`
	ValidUntil     *time.Time `json:"valid_until"`
	IsActive       bool       `json:"is_active"`
}

type ApplyDiscountResponse struct {
	OriginalAmount float64 `json:"original_amount"`
	DiscountAmount float64 `json:"discount_amount"`
	FinalAmount    float64 `json:"final_amount"`
	DiscountCode   string  `json:"discount_code"`
	DiscountType   string  `json:"discount_type"`
	DiscountValue  float64 `json:"discount_value"`
}
