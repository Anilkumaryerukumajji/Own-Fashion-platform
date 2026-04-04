package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fashion-platform/cart-service/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CartRepository interface {
	GetOrCreateCart(ctx context.Context, tenantID uuid.UUID, userID *uuid.UUID, sessionID string) (*model.Cart, error)
	GetCartByID(ctx context.Context, cartID uuid.UUID) (*model.Cart, error)
	GetCartItems(ctx context.Context, cartID uuid.UUID) ([]model.CartItem, error)
	AddItem(ctx context.Context, item *model.CartItem) error
	GetItem(ctx context.Context, cartID, variantID uuid.UUID) (*model.CartItem, error)
	UpdateItemQuantity(ctx context.Context, itemID uuid.UUID, quantity int) error
	RemoveItem(ctx context.Context, itemID uuid.UUID) error
	ClearCart(ctx context.Context, cartID uuid.UUID) error
	MergeCarts(ctx context.Context, guestCartID, userCartID uuid.UUID) error
	UpdateCartStatus(ctx context.Context, cartID uuid.UUID, status string) error
}

type cartRepo struct {
	db *gorm.DB
}

func NewCartRepository(db *gorm.DB) CartRepository {
	return &cartRepo{db: db}
}

func (r *cartRepo) GetOrCreateCart(ctx context.Context, tenantID uuid.UUID, userID *uuid.UUID, sessionID string) (*model.Cart, error) {
	var cart model.Cart
	query := r.db.WithContext(ctx).Table("shared.carts").
		Where("tenant_id = ? AND status = 'active'", tenantID)
	if userID != nil {
		query = query.Where("user_id = ?", userID)
	} else {
		query = query.Where("session_id = ?", sessionID)
	}
	err := query.First(&cart).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		cart = model.Cart{
			ID:        uuid.New(),
			TenantID:  tenantID,
			UserID:    userID,
			SessionID: sessionID,
			Status:    "active",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := r.db.WithContext(ctx).Table("shared.carts").Create(&cart).Error; err != nil {
			return nil, fmt.Errorf("CartRepo.GetOrCreateCart: %w", err)
		}
		return &cart, nil
	}
	if err != nil {
		return nil, fmt.Errorf("CartRepo.GetOrCreateCart: %w", err)
	}
	return &cart, nil
}

func (r *cartRepo) GetCartByID(ctx context.Context, cartID uuid.UUID) (*model.Cart, error) {
	var cart model.Cart
	err := r.db.WithContext(ctx).Table("shared.carts").
		Where("id = ?", cartID).First(&cart).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("CartRepo.GetCartByID: %w", err)
	}
	return &cart, nil
}

func (r *cartRepo) GetCartItems(ctx context.Context, cartID uuid.UUID) ([]model.CartItem, error) {
	var items []model.CartItem
	if err := r.db.WithContext(ctx).Table("shared.cart_items").
		Where("cart_id = ?", cartID).
		Order("created_at ASC").
		Find(&items).Error; err != nil {
		return nil, fmt.Errorf("CartRepo.GetCartItems: %w", err)
	}
	return items, nil
}

func (r *cartRepo) AddItem(ctx context.Context, item *model.CartItem) error {
	if err := r.db.WithContext(ctx).Table("shared.cart_items").Create(item).Error; err != nil {
		return fmt.Errorf("CartRepo.AddItem: %w", err)
	}
	return nil
}

func (r *cartRepo) GetItem(ctx context.Context, cartID, variantID uuid.UUID) (*model.CartItem, error) {
	var item model.CartItem
	err := r.db.WithContext(ctx).Table("shared.cart_items").
		Where("cart_id = ? AND variant_id = ?", cartID, variantID).
		First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("CartRepo.GetItem: %w", err)
	}
	return &item, nil
}

func (r *cartRepo) UpdateItemQuantity(ctx context.Context, itemID uuid.UUID, quantity int) error {
	return r.db.WithContext(ctx).Table("shared.cart_items").
		Where("id = ?", itemID).
		Updates(map[string]interface{}{"quantity": quantity, "updated_at": time.Now()}).Error
}

func (r *cartRepo) RemoveItem(ctx context.Context, itemID uuid.UUID) error {
	return r.db.WithContext(ctx).Table("shared.cart_items").
		Where("id = ?", itemID).Delete(nil).Error
}

func (r *cartRepo) ClearCart(ctx context.Context, cartID uuid.UUID) error {
	return r.db.WithContext(ctx).Table("shared.cart_items").
		Where("cart_id = ?", cartID).Delete(nil).Error
}

func (r *cartRepo) MergeCarts(ctx context.Context, guestCartID, userCartID uuid.UUID) error {
	var guestItems []model.CartItem
	if err := r.db.WithContext(ctx).Table("shared.cart_items").
		Where("cart_id = ?", guestCartID).Find(&guestItems).Error; err != nil {
		return fmt.Errorf("CartRepo.MergeCarts: %w", err)
	}
	for _, guestItem := range guestItems {
		var existing model.CartItem
		err := r.db.WithContext(ctx).Table("shared.cart_items").
			Where("cart_id = ? AND variant_id = ?", userCartID, guestItem.VariantID).
			First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			guestItem.ID = uuid.New()
			guestItem.CartID = userCartID
			guestItem.CreatedAt = time.Now()
			guestItem.UpdatedAt = time.Now()
			r.db.WithContext(ctx).Table("shared.cart_items").Create(&guestItem)
		} else if err == nil {
			r.db.WithContext(ctx).Table("shared.cart_items").
				Where("id = ?", existing.ID).
				Updates(map[string]interface{}{
					"quantity":   existing.Quantity + guestItem.Quantity,
					"updated_at": time.Now(),
				})
		}
	}
	return r.db.WithContext(ctx).Table("shared.carts").
		Where("id = ?", guestCartID).
		Updates(map[string]interface{}{"status": "merged", "updated_at": time.Now()}).Error
}

func (r *cartRepo) UpdateCartStatus(ctx context.Context, cartID uuid.UUID, status string) error {
	return r.db.WithContext(ctx).Table("shared.carts").
		Where("id = ?", cartID).
		Updates(map[string]interface{}{"status": status, "updated_at": time.Now()}).Error
}
