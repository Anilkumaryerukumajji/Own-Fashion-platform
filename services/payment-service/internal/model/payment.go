package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	PaymentStatusPending    = "pending"
	PaymentStatusProcessing = "processing"
	PaymentStatusSuccess    = "success"
	PaymentStatusFailed     = "failed"
	PaymentStatusRefunded   = "refunded"
	PaymentStatusCancelled  = "cancelled"
)

const (
	MethodUPI        = "upi"
	MethodCard       = "card"
	MethodNetBanking = "netbanking"
	MethodWallet     = "wallet"
	MethodCOD        = "cod"
)

type Payment struct {
	ID               uuid.UUID  `json:"id"                db:"id"`
	TenantID         uuid.UUID  `json:"tenant_id"         db:"tenant_id"`
	OrderID          uuid.UUID  `json:"order_id"          db:"order_id"`
	UserID           uuid.UUID  `json:"user_id"           db:"user_id"`
	Amount           float64    `json:"amount"            db:"amount"`
	Currency         string     `json:"currency"          db:"currency"`
	Method           string     `json:"method"            db:"method"`
	Status           string     `json:"status"            db:"status"`
	GatewayProvider  string     `json:"gateway_provider"  db:"gateway_provider"`
	GatewayOrderID   string     `json:"gateway_order_id"  db:"gateway_order_id"`
	GatewayPaymentID string     `json:"gateway_payment_id" db:"gateway_payment_id"`
	GatewaySignature string     `json:"gateway_signature" db:"gateway_signature"`
	FailureReason    string     `json:"failure_reason"    db:"failure_reason"`
	RefundID         string     `json:"refund_id"         db:"refund_id"`
	RefundAmount     float64    `json:"refund_amount"     db:"refund_amount"`
	Metadata         string     `json:"metadata"          db:"metadata"`
	CreatedAt        time.Time  `json:"created_at"        db:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"        db:"updated_at"`
	PaidAt           *time.Time `json:"paid_at"           db:"paid_at"`
	RefundedAt       *time.Time `json:"refunded_at"       db:"refunded_at"`
}

type PaymentAttempt struct {
	ID        uuid.UUID `json:"id"         db:"id"`
	PaymentID uuid.UUID `json:"payment_id" db:"payment_id"`
	Status    string    `json:"status"     db:"status"`
	ErrorCode string    `json:"error_code" db:"error_code"`
	ErrorMsg  string    `json:"error_msg"  db:"error_msg"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type InitiatePaymentRequest struct {
	OrderID  string  `json:"order_id"  binding:"required,uuid"`
	Amount   float64 `json:"amount"    binding:"required,min=1"`
	Currency string  `json:"currency"  binding:"omitempty,len=3"`
	Method   string  `json:"method"    binding:"required,oneof=upi card netbanking wallet cod"`
	Metadata string  `json:"metadata"  binding:"omitempty"`
}

type ConfirmPaymentRequest struct {
	GatewayOrderID   string `json:"gateway_order_id"   binding:"required"`
	GatewayPaymentID string `json:"gateway_payment_id" binding:"required"`
	GatewaySignature string `json:"gateway_signature"  binding:"omitempty"`
}

type RefundPaymentRequest struct {
	Amount float64 `json:"amount" binding:"required,min=1"`
	Reason string  `json:"reason" binding:"required"`
}

type PaymentResponse struct {
	ID               uuid.UUID        `json:"id"`
	TenantID         uuid.UUID        `json:"tenant_id"`
	OrderID          uuid.UUID        `json:"order_id"`
	UserID           uuid.UUID        `json:"user_id"`
	Amount           float64          `json:"amount"`
	Currency         string           `json:"currency"`
	Method           string           `json:"method"`
	Status           string           `json:"status"`
	GatewayProvider  string           `json:"gateway_provider"`
	GatewayOrderID   string           `json:"gateway_order_id"`
	GatewayPaymentID string           `json:"gateway_payment_id"`
	FailureReason    string           `json:"failure_reason"`
	RefundID         string           `json:"refund_id"`
	RefundAmount     float64          `json:"refund_amount"`
	Attempts         []PaymentAttempt `json:"attempts"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
	PaidAt           *time.Time       `json:"paid_at"`
	RefundedAt       *time.Time       `json:"refunded_at"`
}
