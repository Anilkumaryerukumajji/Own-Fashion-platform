package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fashion-platform/pricing-service/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PricingRepository interface {
	SetPrice(ctx context.Context, price *model.Price) error
	GetPrice(ctx context.Context, tenantID, variantID uuid.UUID) (*model.Price, error)
	GetPricesByVariants(ctx context.Context, tenantID uuid.UUID, variantIDs []uuid.UUID) ([]*model.Price, error)
	CreateDiscount(ctx context.Context, discount *model.Discount) error
	GetDiscountByCode(ctx context.Context, tenantID uuid.UUID, code string) (*model.Discount, error)
	ListDiscounts(ctx context.Context, tenantID uuid.UUID) ([]*model.Discount, error)
	IncrementDiscountUsage(ctx context.Context, discountID uuid.UUID) error
	DeactivateDiscount(ctx context.Context, tenantID uuid.UUID, code string) error
}

type pricingRepo struct {
	db *gorm.DB
}

func NewPricingRepository(db *gorm.DB) PricingRepository {
	return &pricingRepo{db: db}
}

func (r *pricingRepo) SetPrice(ctx context.Context, price *model.Price) error {
	var existing model.Price
	err := r.db.WithContext(ctx).Table("shared.prices").
		Where("tenant_id = ? AND variant_id = ?", price.TenantID, price.VariantID).
		First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := r.db.WithContext(ctx).Table("shared.prices").Create(price).Error; err != nil {
			return fmt.Errorf("PricingRepo.SetPrice create: %w", err)
		}
		return nil
	}
	if err != nil {
		return fmt.Errorf("PricingRepo.SetPrice find: %w", err)
	}
	if err := r.db.WithContext(ctx).Table("shared.prices").
		Where("id = ?", existing.ID).
		Updates(map[string]interface{}{
			"base_price":  price.BasePrice,
			"sale_price":  price.SalePrice,
			"currency":    price.Currency,
			"valid_from":  price.ValidFrom,
			"valid_until": price.ValidUntil,
			"is_active":   true,
			"updated_at":  time.Now(),
		}).Error; err != nil {
		return fmt.Errorf("PricingRepo.SetPrice update: %w", err)
	}
	return nil
}

func (r *pricingRepo) GetPrice(ctx context.Context, tenantID, variantID uuid.UUID) (*model.Price, error) {
	var price model.Price
	err := r.db.WithContext(ctx).Table("shared.prices").
		Where("tenant_id = ? AND variant_id = ? AND is_active = true", tenantID, variantID).
		First(&price).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("PricingRepo.GetPrice: %w", err)
	}
	return &price, nil
}

func (r *pricingRepo) GetPricesByVariants(ctx context.Context, tenantID uuid.UUID, variantIDs []uuid.UUID) ([]*model.Price, error) {
	var prices []*model.Price
	if err := r.db.WithContext(ctx).Table("shared.prices").
		Where("tenant_id = ? AND variant_id IN ? AND is_active = true", tenantID, variantIDs).
		Find(&prices).Error; err != nil {
		return nil, fmt.Errorf("PricingRepo.GetPricesByVariants: %w", err)
	}
	return prices, nil
}

func (r *pricingRepo) CreateDiscount(ctx context.Context, discount *model.Discount) error {
	if err := r.db.WithContext(ctx).Table("shared.discounts").Create(discount).Error; err != nil {
		return fmt.Errorf("PricingRepo.CreateDiscount: %w", err)
	}
	return nil
}

func (r *pricingRepo) GetDiscountByCode(ctx context.Context, tenantID uuid.UUID, code string) (*model.Discount, error) {
	var discount model.Discount
	err := r.db.WithContext(ctx).Table("shared.discounts").
		Where("tenant_id = ? AND code = ? AND is_active = true", tenantID, code).
		First(&discount).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("PricingRepo.GetDiscountByCode: %w", err)
	}
	return &discount, nil
}

func (r *pricingRepo) ListDiscounts(ctx context.Context, tenantID uuid.UUID) ([]*model.Discount, error) {
	var discounts []*model.Discount
	if err := r.db.WithContext(ctx).Table("shared.discounts").
		Where("tenant_id = ?", tenantID).
		Order("created_at DESC").
		Find(&discounts).Error; err != nil {
		return nil, fmt.Errorf("PricingRepo.ListDiscounts: %w", err)
	}
	return discounts, nil
}

func (r *pricingRepo) IncrementDiscountUsage(ctx context.Context, discountID uuid.UUID) error {
	return r.db.WithContext(ctx).Table("shared.discounts").
		Where("id = ?", discountID).
		Updates(map[string]interface{}{
			"used_count": gorm.Expr("used_count + 1"),
			"updated_at": time.Now(),
		}).Error
}

func (r *pricingRepo) DeactivateDiscount(ctx context.Context, tenantID uuid.UUID, code string) error {
	return r.db.WithContext(ctx).Table("shared.discounts").
		Where("tenant_id = ? AND code = ?", tenantID, code).
		Updates(map[string]interface{}{"is_active": false, "updated_at": time.Now()}).Error
}
