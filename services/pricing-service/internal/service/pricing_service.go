package service

import (
	"context"
	"fmt"
	"time"

	"github.com/fashion-platform/pricing-service/internal/model"
	"github.com/fashion-platform/pricing-service/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type PricingService interface {
	SetPrice(ctx context.Context, tenantID uuid.UUID, req *model.SetPriceRequest) (*model.PriceResponse, error)
	GetPrice(ctx context.Context, tenantID, variantID uuid.UUID) (*model.PriceResponse, error)
	GetPrices(ctx context.Context, tenantID uuid.UUID, req *model.CalculatePriceRequest) ([]*model.PriceResponse, error)
	CreateDiscount(ctx context.Context, tenantID uuid.UUID, req *model.CreateDiscountRequest) (*model.Discount, error)
	GetDiscount(ctx context.Context, tenantID uuid.UUID, code string) (*model.DiscountResponse, error)
	ListDiscounts(ctx context.Context, tenantID uuid.UUID) ([]*model.Discount, error)
	ApplyDiscount(ctx context.Context, tenantID uuid.UUID, req *model.ApplyDiscountRequest) (*model.ApplyDiscountResponse, error)
	DeactivateDiscount(ctx context.Context, tenantID uuid.UUID, code string) error
}

type pricingService struct {
	repo repository.PricingRepository
	log  *zap.Logger
}

func NewPricingService(repo repository.PricingRepository, log *zap.Logger) PricingService {
	return &pricingService{repo: repo, log: log}
}

func (s *pricingService) SetPrice(ctx context.Context, tenantID uuid.UUID, req *model.SetPriceRequest) (*model.PriceResponse, error) {
	variantID, _ := uuid.Parse(req.VariantID)
	currency := req.Currency
	if currency == "" {
		currency = "INR"
	}
	validFrom := time.Now()
	if req.ValidFrom != "" {
		if t, err := time.Parse(time.RFC3339, req.ValidFrom); err == nil {
			validFrom = t
		}
	}
	var validUntil *time.Time
	if req.ValidUntil != "" {
		if t, err := time.Parse(time.RFC3339, req.ValidUntil); err == nil {
			validUntil = &t
		}
	}
	price := &model.Price{
		ID:         uuid.New(),
		TenantID:   tenantID,
		VariantID:  variantID,
		BasePrice:  req.BasePrice,
		SalePrice:  req.SalePrice,
		Currency:   currency,
		ValidFrom:  validFrom,
		ValidUntil: validUntil,
		IsActive:   true,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	if err := s.repo.SetPrice(ctx, price); err != nil {
		return nil, fmt.Errorf("PricingService.SetPrice: %w", err)
	}
	return s.buildPriceResponse(price), nil
}

func (s *pricingService) GetPrice(ctx context.Context, tenantID, variantID uuid.UUID) (*model.PriceResponse, error) {
	price, err := s.repo.GetPrice(ctx, tenantID, variantID)
	if err != nil {
		return nil, fmt.Errorf("PricingService.GetPrice: %w", err)
	}
	if price == nil {
		return nil, nil
	}
	return s.buildPriceResponse(price), nil
}

func (s *pricingService) GetPrices(ctx context.Context, tenantID uuid.UUID, req *model.CalculatePriceRequest) ([]*model.PriceResponse, error) {
	variantIDs := make([]uuid.UUID, 0, len(req.VariantIDs))
	for _, id := range req.VariantIDs {
		if parsed, err := uuid.Parse(id); err == nil {
			variantIDs = append(variantIDs, parsed)
		}
	}
	prices, err := s.repo.GetPricesByVariants(ctx, tenantID, variantIDs)
	if err != nil {
		return nil, fmt.Errorf("PricingService.GetPrices: %w", err)
	}
	responses := make([]*model.PriceResponse, 0, len(prices))
	for _, p := range prices {
		responses = append(responses, s.buildPriceResponse(p))
	}
	return responses, nil
}

func (s *pricingService) CreateDiscount(ctx context.Context, tenantID uuid.UUID, req *model.CreateDiscountRequest) (*model.Discount, error) {
	validFrom := time.Now()
	if req.ValidFrom != "" {
		if t, err := time.Parse(time.RFC3339, req.ValidFrom); err == nil {
			validFrom = t
		}
	}
	var validUntil *time.Time
	if req.ValidUntil != "" {
		if t, err := time.Parse(time.RFC3339, req.ValidUntil); err == nil {
			validUntil = &t
		}
	}
	discount := &model.Discount{
		ID:             uuid.New(),
		TenantID:       tenantID,
		Code:           req.Code,
		Type:           req.Type,
		Value:          req.Value,
		MinOrderAmount: req.MinOrderAmount,
		MaxUses:        req.MaxUses,
		UsedCount:      0,
		ValidFrom:      validFrom,
		ValidUntil:     validUntil,
		IsActive:       true,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	if err := s.repo.CreateDiscount(ctx, discount); err != nil {
		return nil, fmt.Errorf("PricingService.CreateDiscount: %w", err)
	}
	return discount, nil
}

func (s *pricingService) GetDiscount(ctx context.Context, tenantID uuid.UUID, code string) (*model.DiscountResponse, error) {
	discount, err := s.repo.GetDiscountByCode(ctx, tenantID, code)
	if err != nil {
		return nil, fmt.Errorf("PricingService.GetDiscount: %w", err)
	}
	if discount == nil {
		return nil, nil
	}
	return &model.DiscountResponse{
		Code:           discount.Code,
		Type:           discount.Type,
		Value:          discount.Value,
		MinOrderAmount: discount.MinOrderAmount,
		ValidUntil:     discount.ValidUntil,
		IsActive:       discount.IsActive,
	}, nil
}

func (s *pricingService) ListDiscounts(ctx context.Context, tenantID uuid.UUID) ([]*model.Discount, error) {
	discounts, err := s.repo.ListDiscounts(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("PricingService.ListDiscounts: %w", err)
	}
	return discounts, nil
}

func (s *pricingService) ApplyDiscount(ctx context.Context, tenantID uuid.UUID, req *model.ApplyDiscountRequest) (*model.ApplyDiscountResponse, error) {
	discount, err := s.repo.GetDiscountByCode(ctx, tenantID, req.Code)
	if err != nil {
		return nil, fmt.Errorf("PricingService.ApplyDiscount: %w", err)
	}
	if discount == nil {
		return nil, fmt.Errorf("discount code not found or inactive")
	}
	if req.OrderAmount < discount.MinOrderAmount {
		return nil, fmt.Errorf("order amount %.2f is below minimum %.2f for this discount", req.OrderAmount, discount.MinOrderAmount)
	}
	if discount.MaxUses > 0 && discount.UsedCount >= discount.MaxUses {
		return nil, fmt.Errorf("discount code has reached maximum uses")
	}
	now := time.Now()
	if now.Before(discount.ValidFrom) {
		return nil, fmt.Errorf("discount code is not yet valid")
	}
	if discount.ValidUntil != nil && now.After(*discount.ValidUntil) {
		return nil, fmt.Errorf("discount code has expired")
	}
	var discountAmount float64
	if discount.Type == "percentage" {
		discountAmount = req.OrderAmount * discount.Value / 100
	} else {
		discountAmount = discount.Value
		if discountAmount > req.OrderAmount {
			discountAmount = req.OrderAmount
		}
	}
	finalAmount := req.OrderAmount - discountAmount
	_ = s.repo.IncrementDiscountUsage(ctx, discount.ID)
	return &model.ApplyDiscountResponse{
		OriginalAmount: req.OrderAmount,
		DiscountAmount: discountAmount,
		FinalAmount:    finalAmount,
		DiscountCode:   discount.Code,
		DiscountType:   discount.Type,
		DiscountValue:  discount.Value,
	}, nil
}

func (s *pricingService) DeactivateDiscount(ctx context.Context, tenantID uuid.UUID, code string) error {
	return s.repo.DeactivateDiscount(ctx, tenantID, code)
}

func (s *pricingService) buildPriceResponse(price *model.Price) *model.PriceResponse {
	effectivePrice := price.BasePrice
	isOnSale := false
	if price.SalePrice != nil && *price.SalePrice < price.BasePrice {
		effectivePrice = *price.SalePrice
		isOnSale = true
	}
	return &model.PriceResponse{
		VariantID:      price.VariantID,
		BasePrice:      price.BasePrice,
		SalePrice:      price.SalePrice,
		EffectivePrice: effectivePrice,
		Currency:       price.Currency,
		IsOnSale:       isOnSale,
	}
}
