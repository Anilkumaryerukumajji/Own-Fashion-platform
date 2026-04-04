package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fashion-platform/inventory-service/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type InventoryRepository interface {
	GetOrCreate(ctx context.Context, tenantID, variantID uuid.UUID, warehouse string) (*model.Inventory, error)
	GetByVariant(ctx context.Context, variantID uuid.UUID, warehouse string) (*model.Inventory, error)
	ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]*model.Inventory, error)
	SetQuantity(ctx context.Context, tenantID, variantID uuid.UUID, warehouse string, qty int) error
	AdjustQuantity(ctx context.Context, variantID uuid.UUID, warehouse string, delta int) (*model.Inventory, error)
	ReserveStock(ctx context.Context, inv *model.Inventory, qty int) error
	ReleaseStock(ctx context.Context, inv *model.Inventory, qty int) error
	CommitReservation(ctx context.Context, referenceID string) error

	CreateReservation(ctx context.Context, r *model.StockReservation) error
	GetActiveReservation(ctx context.Context, variantID uuid.UUID, referenceID string) (*model.StockReservation, error)
	ReleaseReservationsByReference(ctx context.Context, referenceID string) ([]*model.StockReservation, error)
	ExpireOldReservations(ctx context.Context) error

	CreateMovement(ctx context.Context, m *model.StockMovement) error
}

type inventoryRepo struct {
	db *gorm.DB
}

func NewInventoryRepository(db *gorm.DB) InventoryRepository {
	return &inventoryRepo{db: db}
}

func (r *inventoryRepo) GetOrCreate(ctx context.Context, tenantID, variantID uuid.UUID, warehouse string) (*model.Inventory, error) {
	if warehouse == "" {
		warehouse = "main"
	}
	var inv model.Inventory
	err := r.db.WithContext(ctx).Table("shared.inventory").
		Where("variant_id = ? AND warehouse = ?", variantID, warehouse).
		First(&inv).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		inv = model.Inventory{
			ID:               uuid.New(),
			TenantID:         tenantID,
			VariantID:        variantID,
			Warehouse:        warehouse,
			QuantityTotal:    0,
			QuantityReserved: 0,
			ReorderPoint:     5,
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		}
		if err := r.db.WithContext(ctx).Table("shared.inventory").Create(&inv).Error; err != nil {
			return nil, fmt.Errorf("InventoryRepo.GetOrCreate: %w", err)
		}
		return &inv, nil
	}
	if err != nil {
		return nil, fmt.Errorf("InventoryRepo.GetOrCreate: %w", err)
	}
	return &inv, nil
}

func (r *inventoryRepo) GetByVariant(ctx context.Context, variantID uuid.UUID, warehouse string) (*model.Inventory, error) {
	if warehouse == "" {
		warehouse = "main"
	}
	var inv model.Inventory
	err := r.db.WithContext(ctx).Table("shared.inventory").
		Where("variant_id = ? AND warehouse = ?", variantID, warehouse).
		First(&inv).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("InventoryRepo.GetByVariant: %w", err)
	}
	return &inv, nil
}

func (r *inventoryRepo) ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]*model.Inventory, error) {
	var items []*model.Inventory
	if err := r.db.WithContext(ctx).Table("shared.inventory").
		Where("tenant_id = ?", tenantID).
		Order("updated_at DESC").
		Find(&items).Error; err != nil {
		return nil, fmt.Errorf("InventoryRepo.ListByTenant: %w", err)
	}
	return items, nil
}

func (r *inventoryRepo) SetQuantity(ctx context.Context, tenantID, variantID uuid.UUID, warehouse string, qty int) error {
	if warehouse == "" {
		warehouse = "main"
	}
	return r.db.WithContext(ctx).Table("shared.inventory").
		Where("variant_id = ? AND warehouse = ?", variantID, warehouse).
		Updates(map[string]interface{}{
			"quantity_total": qty,
			"updated_at":     time.Now(),
		}).Error
}

func (r *inventoryRepo) AdjustQuantity(ctx context.Context, variantID uuid.UUID, warehouse string, delta int) (*model.Inventory, error) {
	if warehouse == "" {
		warehouse = "main"
	}
	var inv model.Inventory
	err := r.db.WithContext(ctx).Table("shared.inventory").
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("variant_id = ? AND warehouse = ?", variantID, warehouse).
		First(&inv).Error
	if err != nil {
		return nil, fmt.Errorf("InventoryRepo.AdjustQuantity lock: %w", err)
	}

	newQty := inv.QuantityTotal + delta
	if newQty < 0 {
		return nil, fmt.Errorf("insufficient stock: available %d, requested adjustment %d", inv.QuantityTotal, delta)
	}

	inv.QuantityTotal = newQty
	inv.UpdatedAt = time.Now()

	if err := r.db.WithContext(ctx).Table("shared.inventory").
		Where("id = ?", inv.ID).
		Updates(map[string]interface{}{
			"quantity_total": inv.QuantityTotal,
			"updated_at":     inv.UpdatedAt,
		}).Error; err != nil {
		return nil, fmt.Errorf("InventoryRepo.AdjustQuantity update: %w", err)
	}
	return &inv, nil
}

func (r *inventoryRepo) ReserveStock(ctx context.Context, inv *model.Inventory, qty int) error {
	return r.db.WithContext(ctx).Table("shared.inventory").
		Where("id = ? AND (quantity_total - quantity_reserved) >= ?", inv.ID, qty).
		Updates(map[string]interface{}{
			"quantity_reserved": gorm.Expr("quantity_reserved + ?", qty),
			"updated_at":        time.Now(),
		}).Error
}

func (r *inventoryRepo) ReleaseStock(ctx context.Context, inv *model.Inventory, qty int) error {
	return r.db.WithContext(ctx).Table("shared.inventory").
		Where("id = ?", inv.ID).
		Updates(map[string]interface{}{
			"quantity_reserved": gorm.Expr("GREATEST(0, quantity_reserved - ?)", qty),
			"updated_at":        time.Now(),
		}).Error
}

func (r *inventoryRepo) CommitReservation(ctx context.Context, referenceID string) error {
	// Find all active reservations for this reference
	var reservations []*model.StockReservation
	if err := r.db.WithContext(ctx).Table("shared.stock_reservations").
		Where("reference_id = ? AND status = 'active'", referenceID).
		Find(&reservations).Error; err != nil {
		return fmt.Errorf("InventoryRepo.CommitReservation find: %w", err)
	}

	for _, res := range reservations {
		// Deduct from total and reserved simultaneously
		if err := r.db.WithContext(ctx).Table("shared.inventory").
			Where("variant_id = ?", res.VariantID).
			Updates(map[string]interface{}{
				"quantity_total":    gorm.Expr("quantity_total - ?", res.Quantity),
				"quantity_reserved": gorm.Expr("GREATEST(0, quantity_reserved - ?)", res.Quantity),
				"updated_at":        time.Now(),
			}).Error; err != nil {
			return fmt.Errorf("InventoryRepo.CommitReservation deduct: %w", err)
		}
	}

	// Mark reservations as committed
	return r.db.WithContext(ctx).Table("shared.stock_reservations").
		Where("reference_id = ? AND status = 'active'", referenceID).
		Updates(map[string]interface{}{"status": "committed"}).Error
}

func (r *inventoryRepo) CreateReservation(ctx context.Context, res *model.StockReservation) error {
	if err := r.db.WithContext(ctx).Table("shared.stock_reservations").Create(res).Error; err != nil {
		return fmt.Errorf("InventoryRepo.CreateReservation: %w", err)
	}
	return nil
}

func (r *inventoryRepo) GetActiveReservation(ctx context.Context, variantID uuid.UUID, referenceID string) (*model.StockReservation, error) {
	var res model.StockReservation
	err := r.db.WithContext(ctx).Table("shared.stock_reservations").
		Where("variant_id = ? AND reference_id = ? AND status = 'active'", variantID, referenceID).
		First(&res).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("InventoryRepo.GetActiveReservation: %w", err)
	}
	return &res, nil
}

func (r *inventoryRepo) ReleaseReservationsByReference(ctx context.Context, referenceID string) ([]*model.StockReservation, error) {
	var reservations []*model.StockReservation
	if err := r.db.WithContext(ctx).Table("shared.stock_reservations").
		Where("reference_id = ? AND status = 'active'", referenceID).
		Find(&reservations).Error; err != nil {
		return nil, fmt.Errorf("InventoryRepo.ReleaseReservationsByReference find: %w", err)
	}

	if len(reservations) == 0 {
		return reservations, nil
	}

	now := time.Now()
	if err := r.db.WithContext(ctx).Table("shared.stock_reservations").
		Where("reference_id = ? AND status = 'active'", referenceID).
		Updates(map[string]interface{}{
			"status":      "released",
			"released_at": now,
		}).Error; err != nil {
		return nil, fmt.Errorf("InventoryRepo.ReleaseReservationsByReference update: %w", err)
	}
	return reservations, nil
}

func (r *inventoryRepo) ExpireOldReservations(ctx context.Context) error {
	var reservations []*model.StockReservation
	if err := r.db.WithContext(ctx).Table("shared.stock_reservations").
		Where("status = 'active' AND expires_at < NOW()").
		Find(&reservations).Error; err != nil {
		return fmt.Errorf("InventoryRepo.ExpireOldReservations find: %w", err)
	}

	for _, res := range reservations {
		inv, err := r.GetByVariant(ctx, res.VariantID, "main")
		if err != nil || inv == nil {
			continue
		}
		_ = r.ReleaseStock(ctx, inv, res.Quantity)
	}

	return r.db.WithContext(ctx).Table("shared.stock_reservations").
		Where("status = 'active' AND expires_at < NOW()").
		Updates(map[string]interface{}{
			"status":      "expired",
			"released_at": time.Now(),
		}).Error
}

func (r *inventoryRepo) CreateMovement(ctx context.Context, m *model.StockMovement) error {
	if err := r.db.WithContext(ctx).Table("shared.stock_movements").Create(m).Error; err != nil {
		return fmt.Errorf("InventoryRepo.CreateMovement: %w", err)
	}
	return nil
}