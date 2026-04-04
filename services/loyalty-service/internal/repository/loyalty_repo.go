package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fashion-platform/loyalty-service/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LoyaltyRepository interface {
	GetOrCreateAccount(ctx context.Context, tenantID, userID uuid.UUID) (*model.LoyaltyAccount, error)
	GetAccount(ctx context.Context, tenantID, userID uuid.UUID) (*model.LoyaltyAccount, error)
	UpdateAccount(ctx context.Context, tenantID, userID uuid.UUID, pointsDelta, lifetimeDelta int, tier string) (*model.LoyaltyAccount, error)
	CreateTransaction(ctx context.Context, txn *model.PointTransaction) error
	ListTransactions(ctx context.Context, tenantID, userID uuid.UUID, limit, offset int) ([]model.PointTransaction, int64, error)
	GetRuleByEvent(ctx context.Context, tenantID uuid.UUID, eventType string) (*model.LoyaltyRule, error)
	UpsertRule(ctx context.Context, rule *model.LoyaltyRule) error
	ListRules(ctx context.Context, tenantID uuid.UUID) ([]model.LoyaltyRule, error)
}

type loyaltyRepo struct {
	db *gorm.DB
}

func NewLoyaltyRepository(db *gorm.DB) LoyaltyRepository {
	return &loyaltyRepo{db: db}
}

func (r *loyaltyRepo) GetOrCreateAccount(ctx context.Context, tenantID, userID uuid.UUID) (*model.LoyaltyAccount, error) {
	var acc model.LoyaltyAccount
	err := r.db.WithContext(ctx).Table("shared.loyalty_accounts").
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		First(&acc).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		acc = model.LoyaltyAccount{
			ID:             uuid.New(),
			TenantID:       tenantID,
			UserID:         userID,
			Points:         0,
			LifetimePoints: 0,
			Tier:           model.TierBronze,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}
		if err := r.db.WithContext(ctx).Table("shared.loyalty_accounts").Create(&acc).Error; err != nil {
			return nil, fmt.Errorf("LoyaltyRepo.GetOrCreate: %w", err)
		}
		return &acc, nil
	}
	if err != nil {
		return nil, fmt.Errorf("LoyaltyRepo.GetOrCreate: %w", err)
	}
	return &acc, nil
}

func (r *loyaltyRepo) GetAccount(ctx context.Context, tenantID, userID uuid.UUID) (*model.LoyaltyAccount, error) {
	var acc model.LoyaltyAccount
	err := r.db.WithContext(ctx).Table("shared.loyalty_accounts").
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		First(&acc).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("LoyaltyRepo.GetAccount: %w", err)
	}
	return &acc, nil
}

func (r *loyaltyRepo) UpdateAccount(ctx context.Context, tenantID, userID uuid.UUID, pointsDelta, lifetimeDelta int, tier string) (*model.LoyaltyAccount, error) {
	updates := map[string]interface{}{
		"points":          gorm.Expr("points + ?", pointsDelta),
		"lifetime_points": gorm.Expr("lifetime_points + ?", lifetimeDelta),
		"updated_at":      time.Now(),
	}
	if tier != "" {
		updates["tier"] = tier
	}
	if err := r.db.WithContext(ctx).Table("shared.loyalty_accounts").
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("LoyaltyRepo.UpdateAccount: %w", err)
	}
	return r.GetAccount(ctx, tenantID, userID)
}

func (r *loyaltyRepo) CreateTransaction(ctx context.Context, txn *model.PointTransaction) error {
	if err := r.db.WithContext(ctx).Table("shared.loyalty_transactions").Create(txn).Error; err != nil {
		return fmt.Errorf("LoyaltyRepo.CreateTransaction: %w", err)
	}
	return nil
}

func (r *loyaltyRepo) ListTransactions(ctx context.Context, tenantID, userID uuid.UUID, limit, offset int) ([]model.PointTransaction, int64, error) {
	query := r.db.WithContext(ctx).Table("shared.loyalty_transactions").
		Where("tenant_id = ? AND user_id = ?", tenantID, userID)
	var total int64
	query.Count(&total)
	var txns []model.PointTransaction
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&txns).Error; err != nil {
		return nil, 0, fmt.Errorf("LoyaltyRepo.ListTransactions: %w", err)
	}
	return txns, total, nil
}

func (r *loyaltyRepo) GetRuleByEvent(ctx context.Context, tenantID uuid.UUID, eventType string) (*model.LoyaltyRule, error) {
	var rule model.LoyaltyRule
	err := r.db.WithContext(ctx).Table("shared.loyalty_rules").
		Where("tenant_id = ? AND event_type = ? AND is_active = true", tenantID, eventType).
		First(&rule).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("LoyaltyRepo.GetRuleByEvent: %w", err)
	}
	return &rule, nil
}

func (r *loyaltyRepo) UpsertRule(ctx context.Context, rule *model.LoyaltyRule) error {
	return r.db.WithContext(ctx).Table("shared.loyalty_rules").
		Where("tenant_id = ? AND event_type = ?", rule.TenantID, rule.EventType).
		Assign(map[string]interface{}{
			"name":             rule.Name,
			"points_per_unit":  rule.PointsPerUnit,
			"min_order_amount": rule.MinOrderAmount,
			"max_points":       rule.MaxPoints,
			"is_active":        rule.IsActive,
			"updated_at":       time.Now(),
		}).FirstOrCreate(rule).Error
}

func (r *loyaltyRepo) ListRules(ctx context.Context, tenantID uuid.UUID) ([]model.LoyaltyRule, error) {
	var rules []model.LoyaltyRule
	if err := r.db.WithContext(ctx).Table("shared.loyalty_rules").
		Where("tenant_id = ?", tenantID).
		Order("event_type").Find(&rules).Error; err != nil {
		return nil, fmt.Errorf("LoyaltyRepo.ListRules: %w", err)
	}
	return rules, nil
}
