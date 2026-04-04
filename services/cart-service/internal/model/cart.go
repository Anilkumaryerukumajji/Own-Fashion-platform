package model

import (
	"time"
	"github.com/google/uuid"
)

type Cart struct {
	ID        uuid.UUID  `json:"id"         db:"id"`
	TenantID  uuid.UUID  `json:"tenant_id"  db:"tenant_id"`
	UserID    *uuid.UUID `json:"user_id"    db:"user_id"`
	SessionID string     `json:"session_id" db:"session_id"`
	Status    string     `json:"status"     db:"status"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
}

type CartItem struct {
	ID        uuid.UUID `json:"id"         db:"id"`
	CartID    uuid.UUID `json:"cart_id"    db:"cart_id"`
	TenantID  uuid.UUID `json:"tenant_id"  db:"tenant_id"`
	ProductID uuid.UUID `json:"product_id" db:"product_id"`
	VariantID uuid.UUID `json:"variant_id" db:"variant_id"`
	Quantity  int       `json:"quantity"   db:"quantity"`
	UnitPrice float64   `json:"unit_price" db:"unit_price"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type AddItemRequest struct {
	ProductID string  `json:"product_id" binding:"required,uuid"`
	VariantID string  `json:"variant_id" binding:"required,uuid"`
	Quantity  int     `json:"quantity"   binding:"required,min=1"`
	UnitPrice float64 `json:"unit_price" binding:"required,min=0"`
}

type UpdateItemRequest struct {
	Quantity int `json:"quantity" binding:"required,min=0"`
}

type MergeCartRequest struct {
	SessionID string `json:"session_id" binding:"required"`
}

type CartResponse struct {
	ID        uuid.UUID   `json:"id"`
	TenantID  uuid.UUID   `json:"tenant_id"`
	UserID    *uuid.UUID  `json:"user_id"`
	SessionID string      `json:"session_id"`
	Status    string      `json:"status"`
	Items     []CartItem  `json:"items"`
	Summary   CartSummary `json:"summary"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

type CartSummary struct {
	TotalItems    int     `json:"total_items"`
	TotalQuantity int     `json:"total_quantity"`
	TotalAmount   float64 `json:"total_amount"`
}

type CartAbandonedEvent struct {
	EventType string    `json:"event_type"`
	TenantID  string    `json:"tenant_id"`
	CartID    string    `json:"cart_id"`
	UserID    string    `json:"user_id,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}
