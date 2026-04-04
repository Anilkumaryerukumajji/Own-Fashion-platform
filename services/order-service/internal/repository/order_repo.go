package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fashion-platform/order-service/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrderRepository interface {
	CreateOrder(ctx context.Context, order *model.Order, items []model.OrderItem, addresses []model.OrderAddress) error
	GetOrderByID(ctx context.Context, orderID uuid.UUID) (*model.Order, error)
	GetOrderByNumber(ctx context.Context, tenantID uuid.UUID, orderNumber string) (*model.Order, error)
	ListOrders(ctx context.Context, tenantID, userID uuid.UUID, status string, limit, offset int) ([]model.Order, int64, error)
	UpdateOrderStatus(ctx context.Context, orderID uuid.UUID, status string, comment string) error
	CancelOrder(ctx context.Context, orderID uuid.UUID, reason string) error
	GetOrderItems(ctx context.Context, orderID uuid.UUID) ([]model.OrderItem, error)
	GetOrderAddresses(ctx context.Context, orderID uuid.UUID) ([]model.OrderAddress, error)
	GetStatusHistory(ctx context.Context, orderID uuid.UUID) ([]model.OrderStatusHistory, error)
}

type orderRepo struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepo{db: db}
}

func (r *orderRepo) CreateOrder(ctx context.Context, order *model.Order, items []model.OrderItem, addresses []model.OrderAddress) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("shared.orders").Create(order).Error; err != nil {
			return fmt.Errorf("OrderRepo.CreateOrder order: %w", err)
		}
		if len(items) > 0 {
			if err := tx.Table("shared.order_items").Create(&items).Error; err != nil {
				return fmt.Errorf("OrderRepo.CreateOrder items: %w", err)
			}
		}
		if len(addresses) > 0 {
			if err := tx.Table("shared.order_addresses").Create(&addresses).Error; err != nil {
				return fmt.Errorf("OrderRepo.CreateOrder addresses: %w", err)
			}
		}
		history := model.OrderStatusHistory{
			ID:        uuid.New(),
			OrderID:   order.ID,
			Status:    order.Status,
			Comment:   "Order created",
			CreatedAt: time.Now(),
		}
		if err := tx.Table("shared.order_status_history").Create(&history).Error; err != nil {
			return fmt.Errorf("OrderRepo.CreateOrder history: %w", err)
		}
		return nil
	})
}

func (r *orderRepo) GetOrderByID(ctx context.Context, orderID uuid.UUID) (*model.Order, error) {
	var order model.Order
	err := r.db.WithContext(ctx).Table("shared.orders").
		Where("id = ?", orderID).First(&order).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("OrderRepo.GetOrderByID: %w", err)
	}
	return &order, nil
}

func (r *orderRepo) GetOrderByNumber(ctx context.Context, tenantID uuid.UUID, orderNumber string) (*model.Order, error) {
	var order model.Order
	err := r.db.WithContext(ctx).Table("shared.orders").
		Where("tenant_id = ? AND order_number = ?", tenantID, orderNumber).First(&order).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("OrderRepo.GetOrderByNumber: %w", err)
	}
	return &order, nil
}

func (r *orderRepo) ListOrders(ctx context.Context, tenantID, userID uuid.UUID, status string, limit, offset int) ([]model.Order, int64, error) {
	query := r.db.WithContext(ctx).Table("shared.orders").
		Where("tenant_id = ? AND user_id = ?", tenantID, userID)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	var total int64
	query.Count(&total)
	var orders []model.Order
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&orders).Error; err != nil {
		return nil, 0, fmt.Errorf("OrderRepo.ListOrders: %w", err)
	}
	return orders, total, nil
}

func (r *orderRepo) UpdateOrderStatus(ctx context.Context, orderID uuid.UUID, status string, comment string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("shared.orders").
			Where("id = ?", orderID).
			Updates(map[string]interface{}{"status": status, "updated_at": time.Now()}).Error; err != nil {
			return err
		}
		history := model.OrderStatusHistory{
			ID:        uuid.New(),
			OrderID:   orderID,
			Status:    status,
			Comment:   comment,
			CreatedAt: time.Now(),
		}
		return tx.Table("shared.order_status_history").Create(&history).Error
	})
}

func (r *orderRepo) CancelOrder(ctx context.Context, orderID uuid.UUID, reason string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("shared.orders").
			Where("id = ?", orderID).
			Updates(map[string]interface{}{
				"status":       model.StatusCancelled,
				"cancelled_at": now,
				"updated_at":   now,
			}).Error; err != nil {
			return err
		}
		history := model.OrderStatusHistory{
			ID:        uuid.New(),
			OrderID:   orderID,
			Status:    model.StatusCancelled,
			Comment:   reason,
			CreatedAt: now,
		}
		return tx.Table("shared.order_status_history").Create(&history).Error
	})
}

func (r *orderRepo) GetOrderItems(ctx context.Context, orderID uuid.UUID) ([]model.OrderItem, error) {
	var items []model.OrderItem
	if err := r.db.WithContext(ctx).Table("shared.order_items").
		Where("order_id = ?", orderID).Find(&items).Error; err != nil {
		return nil, fmt.Errorf("OrderRepo.GetOrderItems: %w", err)
	}
	return items, nil
}

func (r *orderRepo) GetOrderAddresses(ctx context.Context, orderID uuid.UUID) ([]model.OrderAddress, error) {
	var addresses []model.OrderAddress
	if err := r.db.WithContext(ctx).Table("shared.order_addresses").
		Where("order_id = ?", orderID).Find(&addresses).Error; err != nil {
		return nil, fmt.Errorf("OrderRepo.GetOrderAddresses: %w", err)
	}
	return addresses, nil
}

func (r *orderRepo) GetStatusHistory(ctx context.Context, orderID uuid.UUID) ([]model.OrderStatusHistory, error) {
	var history []model.OrderStatusHistory
	if err := r.db.WithContext(ctx).Table("shared.order_status_history").
		Where("order_id = ?", orderID).
		Order("created_at ASC").Find(&history).Error; err != nil {
		return nil, fmt.Errorf("OrderRepo.GetStatusHistory: %w", err)
	}
	return history, nil
}
