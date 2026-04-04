package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	StatusPending    = "pending"
	StatusConfirmed  = "confirmed"
	StatusProcessing = "processing"
	StatusShipped    = "shipped"
	StatusDelivered  = "delivered"
	StatusCancelled  = "cancelled"
	StatusRefunded   = "refunded"
)

type Order struct {
	ID             uuid.UUID  `json:"id"              db:"id"`
	TenantID       uuid.UUID  `json:"tenant_id"       db:"tenant_id"`
	UserID         uuid.UUID  `json:"user_id"         db:"user_id"`
	OrderNumber    string     `json:"order_number"    db:"order_number"`
	Status         string     `json:"status"          db:"status"`
	SubTotal       float64    `json:"sub_total"       db:"sub_total"`
	DiscountAmount float64    `json:"discount_amount" db:"discount_amount"`
	TaxAmount      float64    `json:"tax_amount"      db:"tax_amount"`
	ShippingAmount float64    `json:"shipping_amount" db:"shipping_amount"`
	TotalAmount    float64    `json:"total_amount"    db:"total_amount"`
	Currency       string     `json:"currency"        db:"currency"`
	DiscountCode   string     `json:"discount_code"   db:"discount_code"`
	Notes          string     `json:"notes"           db:"notes"`
	CreatedAt      time.Time  `json:"created_at"      db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"      db:"updated_at"`
	CancelledAt    *time.Time `json:"cancelled_at"    db:"cancelled_at"`
}

type OrderItem struct {
	ID          uuid.UUID `json:"id"           db:"id"`
	OrderID     uuid.UUID `json:"order_id"     db:"order_id"`
	TenantID    uuid.UUID `json:"tenant_id"    db:"tenant_id"`
	ProductID   uuid.UUID `json:"product_id"   db:"product_id"`
	VariantID   uuid.UUID `json:"variant_id"   db:"variant_id"`
	ProductName string    `json:"product_name" db:"product_name"`
	VariantName string    `json:"variant_name" db:"variant_name"`
	SKU         string    `json:"sku"          db:"sku"`
	Quantity    int       `json:"quantity"     db:"quantity"`
	UnitPrice   float64   `json:"unit_price"   db:"unit_price"`
	TotalPrice  float64   `json:"total_price"  db:"total_price"`
	CreatedAt   time.Time `json:"created_at"   db:"created_at"`
}

type OrderAddress struct {
	ID           uuid.UUID `json:"id"            db:"id"`
	OrderID      uuid.UUID `json:"order_id"      db:"order_id"`
	Type         string    `json:"type"          db:"type"`
	FullName     string    `json:"full_name"     db:"full_name"`
	Phone        string    `json:"phone"         db:"phone"`
	AddressLine1 string    `json:"address_line1" db:"address_line1"`
	AddressLine2 string    `json:"address_line2" db:"address_line2"`
	City         string    `json:"city"          db:"city"`
	State        string    `json:"state"         db:"state"`
	PostalCode   string    `json:"postal_code"   db:"postal_code"`
	Country      string    `json:"country"       db:"country"`
}

type OrderStatusHistory struct {
	ID        uuid.UUID `json:"id"         db:"id"`
	OrderID   uuid.UUID `json:"order_id"   db:"order_id"`
	Status    string    `json:"status"     db:"status"`
	Comment   string    `json:"comment"    db:"comment"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type OrderItemInput struct {
	ProductID   string  `json:"product_id"   binding:"required,uuid"`
	VariantID   string  `json:"variant_id"   binding:"required,uuid"`
	ProductName string  `json:"product_name" binding:"required"`
	VariantName string  `json:"variant_name" binding:"omitempty"`
	SKU         string  `json:"sku"          binding:"omitempty"`
	Quantity    int     `json:"quantity"     binding:"required,min=1"`
	UnitPrice   float64 `json:"unit_price"   binding:"required,min=0"`
}

type AddressInput struct {
	FullName     string `json:"full_name"     binding:"required"`
	Phone        string `json:"phone"         binding:"required"`
	AddressLine1 string `json:"address_line1" binding:"required"`
	AddressLine2 string `json:"address_line2" binding:"omitempty"`
	City         string `json:"city"          binding:"required"`
	State        string `json:"state"         binding:"required"`
	PostalCode   string `json:"postal_code"   binding:"required"`
	Country      string `json:"country"       binding:"omitempty"`
}

type CreateOrderRequest struct {
	Items           []OrderItemInput `json:"items"            binding:"required,min=1"`
	ShippingAddress AddressInput     `json:"shipping_address" binding:"required"`
	BillingAddress  *AddressInput    `json:"billing_address"  binding:"omitempty"`
	DiscountCode    string           `json:"discount_code"    binding:"omitempty"`
	Notes           string           `json:"notes"            binding:"omitempty"`
	ShippingAmount  float64          `json:"shipping_amount"  binding:"omitempty,min=0"`
	TaxAmount       float64          `json:"tax_amount"       binding:"omitempty,min=0"`
}

type UpdateStatusRequest struct {
	Status  string `json:"status"  binding:"required"`
	Comment string `json:"comment" binding:"omitempty"`
}

type CancelOrderRequest struct {
	Reason string `json:"reason" binding:"required"`
}

type OrderResponse struct {
	ID              uuid.UUID            `json:"id"`
	TenantID        uuid.UUID            `json:"tenant_id"`
	UserID          uuid.UUID            `json:"user_id"`
	OrderNumber     string               `json:"order_number"`
	Status          string               `json:"status"`
	Items           []OrderItem          `json:"items"`
	ShippingAddress *OrderAddress        `json:"shipping_address"`
	BillingAddress  *OrderAddress        `json:"billing_address"`
	StatusHistory   []OrderStatusHistory `json:"status_history"`
	SubTotal        float64              `json:"sub_total"`
	DiscountAmount  float64              `json:"discount_amount"`
	TaxAmount       float64              `json:"tax_amount"`
	ShippingAmount  float64              `json:"shipping_amount"`
	TotalAmount     float64              `json:"total_amount"`
	Currency        string               `json:"currency"`
	DiscountCode    string               `json:"discount_code"`
	Notes           string               `json:"notes"`
	CreatedAt       time.Time            `json:"created_at"`
	UpdatedAt       time.Time            `json:"updated_at"`
	CancelledAt     *time.Time           `json:"cancelled_at"`
}
