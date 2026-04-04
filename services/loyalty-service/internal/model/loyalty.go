package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	TierBronze   = "bronze"
	TierSilver   = "silver"
	TierGold     = "gold"
	TierPlatinum = "platinum"

	TxnTypeEarn   = "earn"
	TxnTypeRedeem = "redeem"
	TxnTypeExpire = "expire"
	TxnTypeAdjust = "adjust"

	TxnReasonPurchase  = "purchase"
	TxnReasonReview    = "review"
	TxnReasonReferral  = "referral"
	TxnReasonWelcome   = "welcome"
	TxnReasonRedemption = "redemption"
	TxnReasonExpiry    = "expiry"
	TxnReasonAdjustment = "adjustment"
)

var TierThresholds = map[string]int{
	TierBronze:   0,
	TierSilver:   1000,
	TierGold:     5000,
	TierPlatinum: 15000,
}

var TierMultipliers = map[string]float64{
	TierBronze:   1.0,
	TierSilver:   1.25,
	TierGold:     1.5,
	TierPlatinum: 2.0,
}

type LoyaltyAccount struct {
	ID             uuid.UUID `json:"id"`
	TenantID       uuid.UUID `json:"tenant_id"`
	UserID         uuid.UUID `json:"user_id"`
	Points         int       `json:"points"`
	LifetimePoints int       `json:"lifetime_points"`
	Tier           string    `json:"tier"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type PointTransaction struct {
	ID          uuid.UUID `json:"id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	UserID      uuid.UUID `json:"user_id"`
	Type        string    `json:"type"`
	Points      int       `json:"points"`
	Balance     int       `json:"balance"`
	Reason      string    `json:"reason"`
	ReferenceID string    `json:"reference_id"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type LoyaltyRule struct {
	ID             uuid.UUID `json:"id"`
	TenantID       uuid.UUID `json:"tenant_id"`
	Name           string    `json:"name"`
	EventType      string    `json:"event_type"`
	PointsPerUnit  float64   `json:"points_per_unit"`
	MinOrderAmount float64   `json:"min_order_amount"`
	MaxPoints      int       `json:"max_points"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Requests
type EarnPointsRequest struct {
	UserID      string  `json:"user_id"      binding:"required,uuid"`
	OrderID     string  `json:"order_id"     binding:"required"`
	OrderAmount float64 `json:"order_amount" binding:"required,gt=0"`
	Reason      string  `json:"reason"       binding:"omitempty"`
}

type RedeemPointsRequest struct {
	UserID  string `json:"user_id" binding:"required,uuid"`
	Points  int    `json:"points"  binding:"required,gt=0"`
	OrderID string `json:"order_id" binding:"required"`
}

type AdjustPointsRequest struct {
	UserID  string `json:"user_id" binding:"required,uuid"`
	Points  int    `json:"points"  binding:"required"`
	Reason  string `json:"reason"  binding:"required"`
}

type CreateRuleRequest struct {
	Name           string  `json:"name"             binding:"required"`
	EventType      string  `json:"event_type"       binding:"required"`
	PointsPerUnit  float64 `json:"points_per_unit"  binding:"required,gt=0"`
	MinOrderAmount float64 `json:"min_order_amount" binding:"omitempty"`
	MaxPoints      int     `json:"max_points"       binding:"omitempty"`
}

// Responses
type AccountResponse struct {
	Account      *LoyaltyAccount    `json:"account"`
	Transactions []PointTransaction `json:"recent_transactions"`
	NextTier     string             `json:"next_tier,omitempty"`
	PointsToNext int                `json:"points_to_next_tier,omitempty"`
}

type RedeemResponse struct {
	PointsRedeemed int     `json:"points_redeemed"`
	DiscountAmount float64 `json:"discount_amount"`
	RemainingPoints int    `json:"remaining_points"`
}
