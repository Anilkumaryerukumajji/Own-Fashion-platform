package model

import (
	"time"

	"github.com/google/uuid"
)

// ── DB Models ─────────────────────────────────────────────────────────────────

type Inventory struct {
	ID                uuid.UUID `json:"id"                db:"id"`
	TenantID          uuid.UUID `json:"tenant_id"         db:"tenant_id"`
	VariantID         uuid.UUID `json:"variant_id"        db:"variant_id"`
	Warehouse         string    `json:"warehouse"         db:"warehouse"`
	QuantityTotal     int       `json:"quantity_total"    db:"quantity_total"`
	QuantityReserved  int       `json:"quantity_reserved" db:"quantity_reserved"`
	QuantityAvailable int       `json:"quantity_available"`
	ReorderPoint      int       `json:"reorder_point"     db:"reorder_point"`
	CreatedAt         time.Time `json:"created_at"        db:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"        db:"updated_at"`
}

func (i *Inventory) Available() int {
	return i.QuantityTotal - i.QuantityReserved
}

type StockReservation struct {
	ID            uuid.UUID  `json:"id"             db:"id"`
	TenantID      uuid.UUID  `json:"tenant_id"      db:"tenant_id"`
	VariantID     uuid.UUID  `json:"variant_id"     db:"variant_id"`
	ReferenceID   string     `json:"reference_id"   db:"reference_id"`
	ReferenceType string     `json:"reference_type" db:"reference_type"`
	Quantity      int        `json:"quantity"       db:"quantity"`
	Status        string     `json:"status"         db:"status"`
	ExpiresAt     time.Time  `json:"expires_at"     db:"expires_at"`
	CreatedAt     time.Time  `json:"created_at"     db:"created_at"`
	ReleasedAt    *time.Time `json:"released_at"    db:"released_at"`
}

type StockMovement struct {
	ID           uuid.UUID `json:"id"            db:"id"`
	TenantID     uuid.UUID `json:"tenant_id"     db:"tenant_id"`
	VariantID    uuid.UUID `json:"variant_id"    db:"variant_id"`
	MovementType string    `json:"movement_type" db:"movement_type"`
	Quantity     int       `json:"quantity"      db:"quantity"`
	ReferenceID  *string   `json:"reference_id"  db:"reference_id"`
	Notes        *string   `json:"notes"         db:"notes"`
	CreatedAt    time.Time `json:"created_at"    db:"created_at"`
}

// ── Requests ──────────────────────────────────────────────────────────────────

type SetStockRequest struct {
	VariantID string `json:"variant_id" binding:"required,uuid"`
	Warehouse string `json:"warehouse"  binding:"omitempty,max=80"`
	Quantity  int    `json:"quantity"   binding:"required,min=0"`
}

type AdjustStockRequest struct {
	VariantID string `json:"variant_id" binding:"required,uuid"`
	Warehouse string `json:"warehouse"  binding:"omitempty,max=80"`
	Delta     int    `json:"delta"      binding:"required"`
	Notes     string `json:"notes"      binding:"omitempty"`
}

type ReserveStockRequest struct {
	VariantID     string `json:"variant_id"      binding:"required,uuid"`
	Quantity      int    `json:"quantity"        binding:"required,min=1"`
	ReferenceID   string `json:"reference_id"    binding:"required"`
	ReferenceType string `json:"reference_type"  binding:"omitempty,oneof=cart order"`
}

type ReleaseReservationRequest struct {
	ReferenceID string `json:"reference_id" binding:"required"`
}

// ── Responses ─────────────────────────────────────────────────────────────────

type StockLevel struct {
	VariantID         uuid.UUID `json:"variant_id"`
	Warehouse         string    `json:"warehouse"`
	QuantityTotal     int       `json:"quantity_total"`
	QuantityReserved  int       `json:"quantity_reserved"`
	QuantityAvailable int       `json:"quantity_available"`
	IsLowStock        bool      `json:"is_low_stock"`
	IsOutOfStock      bool      `json:"is_out_of_stock"`
}

// ── Kafka Events ──────────────────────────────────────────────────────────────

type LowStockEvent struct {
	EventType         string    `json:"event_type"`
	TenantID          string    `json:"tenant_id"`
	VariantID         string    `json:"variant_id"`
	QuantityAvailable int       `json:"quantity_available"`
	Threshold         int       `json:"threshold"`
	Timestamp         time.Time `json:"timestamp"`
}