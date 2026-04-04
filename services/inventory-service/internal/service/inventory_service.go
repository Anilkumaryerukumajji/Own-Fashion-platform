package service

import (
	"context"
	"fmt"
	"time"

	domainerrors "github.com/fashion-platform/shared/errors"
	"github.com/fashion-platform/inventory-service/internal/event"
	"github.com/fashion-platform/inventory-service/internal/model"
	"github.com/fashion-platform/inventory-service/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type InventoryService interface {
	GetStockLevel(ctx context.Context, variantID uuid.UUID, warehouse string) (*model.StockLevel, error)
	SetStock(ctx context.Context, tenantID uuid.UUID, req *model.SetStockRequest) (*model.StockLevel, error)
	AdjustStock(ctx context.Context, tenantID uuid.UUID, req *model.AdjustStockRequest) (*model.StockLevel, error)
	ReserveStock(ctx context.Context, tenantID uuid.UUID, req *model.ReserveStockRequest) (*model.StockReservation, error)
	ReleaseReservation(ctx context.Context, req *model.ReleaseReservationRequest) error
	ListInventory(ctx context.Context, tenantID uuid.UUID) ([]*model.StockLevel, error)
}

type inventoryService struct {
	repo              repository.InventoryRepository
	producer          *event.Producer
	logger            *zap.Logger
	reservationTTL    time.Duration
	lowStockThreshold int
}

func NewInventoryService(
	repo repository.InventoryRepository,
	producer *event.Producer,
	logger *zap.Logger,
	reservationTTL time.Duration,
	lowStockThreshold int,
) InventoryService {
	return &inventoryService{
		repo:              repo,
		producer:          producer,
		logger:            logger,
		reservationTTL:    reservationTTL,
		lowStockThreshold: lowStockThreshold,
	}
}

func (s *inventoryService) GetStockLevel(ctx context.Context, variantID uuid.UUID, warehouse string) (*model.StockLevel, error) {
	if warehouse == "" {
		warehouse = "main"
	}
	inv, err := s.repo.GetByVariant(ctx, variantID, warehouse)
	if err != nil {
		return nil, fmt.Errorf("InventoryService.GetStockLevel: %w", err)
	}
	if inv == nil {
		return &model.StockLevel{
			VariantID:         variantID,
			Warehouse:         warehouse,
			QuantityTotal:     0,
			QuantityReserved:  0,
			QuantityAvailable: 0,
			IsLowStock:        true,
			IsOutOfStock:      true,
		}, nil
	}
	available := inv.Available()
	return &model.StockLevel{
		VariantID:         inv.VariantID,
		Warehouse:         inv.Warehouse,
		QuantityTotal:     inv.QuantityTotal,
		QuantityReserved:  inv.QuantityReserved,
		QuantityAvailable: available,
		IsLowStock:        available <= s.lowStockThreshold,
		IsOutOfStock:      available <= 0,
	}, nil
}

func (s *inventoryService) SetStock(ctx context.Context, tenantID uuid.UUID, req *model.SetStockRequest) (*model.StockLevel, error) {
	variantID, err := uuid.Parse(req.VariantID)
	if err != nil {
		return nil, &domainerrors.ValidationError{Fields: map[string]string{"variant_id": "invalid uuid"}}
	}

	warehouse := req.Warehouse
	if warehouse == "" {
		warehouse = "main"
	}

	inv, err := s.repo.GetOrCreate(ctx, tenantID, variantID, warehouse)
	if err != nil {
		return nil, fmt.Errorf("InventoryService.SetStock: %w", err)
	}

	oldQty := inv.QuantityTotal
	if err := s.repo.SetQuantity(ctx, tenantID, variantID, warehouse, req.Quantity); err != nil {
		return nil, fmt.Errorf("InventoryService.SetStock set: %w", err)
	}

	// Record movement
	delta := req.Quantity - oldQty
	moveType := "stock_in"
	if delta < 0 {
		moveType = "stock_out"
	}
	notes := fmt.Sprintf("manual set from %d to %d", oldQty, req.Quantity)
	_ = s.repo.CreateMovement(ctx, &model.StockMovement{
		ID:           uuid.New(),
		TenantID:     tenantID,
		VariantID:    variantID,
		MovementType: moveType,
		Quantity:     abs(delta),
		Notes:        &notes,
		CreatedAt:    time.Now(),
	})

	s.logger.Info("stock_set",
		zap.String("variant_id", variantID.String()),
		zap.Int("quantity", req.Quantity),
	)

	return s.GetStockLevel(ctx, variantID, warehouse)
}

func (s *inventoryService) AdjustStock(ctx context.Context, tenantID uuid.UUID, req *model.AdjustStockRequest) (*model.StockLevel, error) {
	variantID, err := uuid.Parse(req.VariantID)
	if err != nil {
		return nil, &domainerrors.ValidationError{Fields: map[string]string{"variant_id": "invalid uuid"}}
	}

	warehouse := req.Warehouse
	if warehouse == "" {
		warehouse = "main"
	}

	// Ensure inventory record exists
	_, err = s.repo.GetOrCreate(ctx, tenantID, variantID, warehouse)
	if err != nil {
		return nil, fmt.Errorf("InventoryService.AdjustStock: %w", err)
	}

	inv, err := s.repo.AdjustQuantity(ctx, variantID, warehouse, req.Delta)
	if err != nil {
		return nil, &domainerrors.BusinessRuleError{
			Code:    "INSUFFICIENT_STOCK",
			Message: err.Error(),
		}
	}

	// Record movement
	moveType := "stock_in"
	if req.Delta < 0 {
		moveType = "stock_out"
	}
	notes := req.Notes
	_ = s.repo.CreateMovement(ctx, &model.StockMovement{
		ID:           uuid.New(),
		TenantID:     tenantID,
		VariantID:    variantID,
		MovementType: moveType,
		Quantity:     abs(req.Delta),
		Notes:        &notes,
		CreatedAt:    time.Now(),
	})

	available := inv.Available()

	// Publish low stock / out of stock events
	if available <= 0 {
		go func() {
			_ = s.producer.Publish(context.Background(), "inventory.out_of_stock", model.LowStockEvent{
				EventType:         "inventory.out_of_stock",
				TenantID:          tenantID.String(),
				VariantID:         variantID.String(),
				QuantityAvailable: 0,
				Threshold:         s.lowStockThreshold,
				Timestamp:         time.Now(),
			})
		}()
	} else if available <= s.lowStockThreshold {
		go func() {
			_ = s.producer.Publish(context.Background(), "inventory.low_stock", model.LowStockEvent{
				EventType:         "inventory.low_stock",
				TenantID:          tenantID.String(),
				VariantID:         variantID.String(),
				QuantityAvailable: available,
				Threshold:         s.lowStockThreshold,
				Timestamp:         time.Now(),
			})
		}()
	}

	return &model.StockLevel{
		VariantID:         inv.VariantID,
		Warehouse:         inv.Warehouse,
		QuantityTotal:     inv.QuantityTotal,
		QuantityReserved:  inv.QuantityReserved,
		QuantityAvailable: available,
		IsLowStock:        available <= s.lowStockThreshold,
		IsOutOfStock:      available <= 0,
	}, nil
}

func (s *inventoryService) ReserveStock(ctx context.Context, tenantID uuid.UUID, req *model.ReserveStockRequest) (*model.StockReservation, error) {
	variantID, err := uuid.Parse(req.VariantID)
	if err != nil {
		return nil, &domainerrors.ValidationError{Fields: map[string]string{"variant_id": "invalid uuid"}}
	}

	inv, err := s.repo.GetByVariant(ctx, variantID, "main")
	if err != nil {
		return nil, fmt.Errorf("InventoryService.ReserveStock: %w", err)
	}
	if inv == nil || inv.Available() < req.Quantity {
		available := 0
		if inv != nil {
			available = inv.Available()
		}
		return nil, &domainerrors.BusinessRuleError{
			Code:    "INSUFFICIENT_STOCK",
			Message: fmt.Sprintf("only %d units available, requested %d", available, req.Quantity),
		}
	}

	// Check for existing reservation for same reference+variant
	existing, err := s.repo.GetActiveReservation(ctx, variantID, req.ReferenceID)
	if err != nil {
		return nil, fmt.Errorf("InventoryService.ReserveStock: %w", err)
	}
	if existing != nil {
		// Release old reservation first
		_ = s.repo.ReleaseStock(ctx, inv, existing.Quantity)
		existing.Status = "released"
		now := time.Now()
		existing.ReleasedAt = &now
	}

	// Reserve stock
	if err := s.repo.ReserveStock(ctx, inv, req.Quantity); err != nil {
		return nil, fmt.Errorf("InventoryService.ReserveStock reserve: %w", err)
	}

	refType := req.ReferenceType
	if refType == "" {
		refType = "cart"
	}

	reservation := &model.StockReservation{
		ID:            uuid.New(),
		TenantID:      tenantID,
		VariantID:     variantID,
		ReferenceID:   req.ReferenceID,
		ReferenceType: refType,
		Quantity:      req.Quantity,
		Status:        "active",
		ExpiresAt:     time.Now().Add(s.reservationTTL),
		CreatedAt:     time.Now(),
	}

	if err := s.repo.CreateReservation(ctx, reservation); err != nil {
		return nil, fmt.Errorf("InventoryService.ReserveStock create: %w", err)
	}

	s.logger.Info("stock_reserved",
		zap.String("variant_id", variantID.String()),
		zap.Int("quantity", req.Quantity),
		zap.String("reference_id", req.ReferenceID),
	)
	return reservation, nil
}

func (s *inventoryService) ReleaseReservation(ctx context.Context, req *model.ReleaseReservationRequest) error {
	reservations, err := s.repo.ReleaseReservationsByReference(ctx, req.ReferenceID)
	if err != nil {
		return fmt.Errorf("InventoryService.ReleaseReservation: %w", err)
	}

	for _, res := range reservations {
		inv, err := s.repo.GetByVariant(ctx, res.VariantID, "main")
		if err != nil || inv == nil {
			continue
		}
		_ = s.repo.ReleaseStock(ctx, inv, res.Quantity)
	}

	s.logger.Info("reservation_released",
		zap.String("reference_id", req.ReferenceID),
		zap.Int("count", len(reservations)),
	)
	return nil
}

func (s *inventoryService) ListInventory(ctx context.Context, tenantID uuid.UUID) ([]*model.StockLevel, error) {
	items, err := s.repo.ListByTenant(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("InventoryService.ListInventory: %w", err)
	}

	levels := make([]*model.StockLevel, len(items))
	for i, inv := range items {
		available := inv.Available()
		levels[i] = &model.StockLevel{
			VariantID:         inv.VariantID,
			Warehouse:         inv.Warehouse,
			QuantityTotal:     inv.QuantityTotal,
			QuantityReserved:  inv.QuantityReserved,
			QuantityAvailable: available,
			IsLowStock:        available <= s.lowStockThreshold,
			IsOutOfStock:      available <= 0,
		}
	}
	return levels, nil
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}