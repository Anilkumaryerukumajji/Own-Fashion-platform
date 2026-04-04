package service

import (
	"context"
	"fmt"
	"time"

	"github.com/fashion-platform/cart-service/internal/event"
	"github.com/fashion-platform/cart-service/internal/model"
	"github.com/fashion-platform/cart-service/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type CartService interface {
	GetCart(ctx context.Context, tenantID uuid.UUID, userID *uuid.UUID, sessionID string) (*model.CartResponse, error)
	AddItem(ctx context.Context, tenantID uuid.UUID, userID *uuid.UUID, sessionID string, req *model.AddItemRequest) (*model.CartResponse, error)
	UpdateItem(ctx context.Context, tenantID uuid.UUID, userID *uuid.UUID, sessionID string, itemID uuid.UUID, req *model.UpdateItemRequest) (*model.CartResponse, error)
	RemoveItem(ctx context.Context, tenantID uuid.UUID, userID *uuid.UUID, sessionID string, itemID uuid.UUID) (*model.CartResponse, error)
	ClearCart(ctx context.Context, tenantID uuid.UUID, userID *uuid.UUID, sessionID string) error
	MergeCart(ctx context.Context, tenantID, userID uuid.UUID, req *model.MergeCartRequest) (*model.CartResponse, error)
}

type cartService struct {
	repo    repository.CartRepository
	producer *event.Producer
	log     *zap.Logger
	cartTTL time.Duration
}

func NewCartService(repo repository.CartRepository, producer *event.Producer, log *zap.Logger, cartTTL time.Duration) CartService {
	return &cartService{repo: repo, producer: producer, log: log, cartTTL: cartTTL}
}

func (s *cartService) GetCart(ctx context.Context, tenantID uuid.UUID, userID *uuid.UUID, sessionID string) (*model.CartResponse, error) {
	cart, err := s.repo.GetOrCreateCart(ctx, tenantID, userID, sessionID)
	if err != nil {
		return nil, fmt.Errorf("CartService.GetCart: %w", err)
	}
	return s.buildResponse(ctx, cart)
}

func (s *cartService) AddItem(ctx context.Context, tenantID uuid.UUID, userID *uuid.UUID, sessionID string, req *model.AddItemRequest) (*model.CartResponse, error) {
	cart, err := s.repo.GetOrCreateCart(ctx, tenantID, userID, sessionID)
	if err != nil {
		return nil, fmt.Errorf("CartService.AddItem: %w", err)
	}
	variantID, _ := uuid.Parse(req.VariantID)
	productID, _ := uuid.Parse(req.ProductID)
	existing, err := s.repo.GetItem(ctx, cart.ID, variantID)
	if err != nil {
		return nil, fmt.Errorf("CartService.AddItem get existing: %w", err)
	}
	if existing != nil {
		if err := s.repo.UpdateItemQuantity(ctx, existing.ID, existing.Quantity+req.Quantity); err != nil {
			return nil, fmt.Errorf("CartService.AddItem update qty: %w", err)
		}
	} else {
		item := &model.CartItem{
			ID:        uuid.New(),
			CartID:    cart.ID,
			TenantID:  tenantID,
			ProductID: productID,
			VariantID: variantID,
			Quantity:  req.Quantity,
			UnitPrice: req.UnitPrice,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := s.repo.AddItem(ctx, item); err != nil {
			return nil, fmt.Errorf("CartService.AddItem: %w", err)
		}
	}
	return s.buildResponse(ctx, cart)
}

func (s *cartService) UpdateItem(ctx context.Context, tenantID uuid.UUID, userID *uuid.UUID, sessionID string, itemID uuid.UUID, req *model.UpdateItemRequest) (*model.CartResponse, error) {
	cart, err := s.repo.GetOrCreateCart(ctx, tenantID, userID, sessionID)
	if err != nil {
		return nil, fmt.Errorf("CartService.UpdateItem: %w", err)
	}
	if req.Quantity == 0 {
		if err := s.repo.RemoveItem(ctx, itemID); err != nil {
			return nil, fmt.Errorf("CartService.UpdateItem remove: %w", err)
		}
	} else {
		if err := s.repo.UpdateItemQuantity(ctx, itemID, req.Quantity); err != nil {
			return nil, fmt.Errorf("CartService.UpdateItem: %w", err)
		}
	}
	return s.buildResponse(ctx, cart)
}

func (s *cartService) RemoveItem(ctx context.Context, tenantID uuid.UUID, userID *uuid.UUID, sessionID string, itemID uuid.UUID) (*model.CartResponse, error) {
	cart, err := s.repo.GetOrCreateCart(ctx, tenantID, userID, sessionID)
	if err != nil {
		return nil, fmt.Errorf("CartService.RemoveItem: %w", err)
	}
	if err := s.repo.RemoveItem(ctx, itemID); err != nil {
		return nil, fmt.Errorf("CartService.RemoveItem: %w", err)
	}
	return s.buildResponse(ctx, cart)
}

func (s *cartService) ClearCart(ctx context.Context, tenantID uuid.UUID, userID *uuid.UUID, sessionID string) error {
	cart, err := s.repo.GetOrCreateCart(ctx, tenantID, userID, sessionID)
	if err != nil {
		return fmt.Errorf("CartService.ClearCart: %w", err)
	}
	if err := s.repo.ClearCart(ctx, cart.ID); err != nil {
		return fmt.Errorf("CartService.ClearCart: %w", err)
	}
	return nil
}

func (s *cartService) MergeCart(ctx context.Context, tenantID, userID uuid.UUID, req *model.MergeCartRequest) (*model.CartResponse, error) {
	guestCart, err := s.repo.GetOrCreateCart(ctx, tenantID, nil, req.SessionID)
	if err != nil {
		return nil, fmt.Errorf("CartService.MergeCart get guest: %w", err)
	}
	userCart, err := s.repo.GetOrCreateCart(ctx, tenantID, &userID, "")
	if err != nil {
		return nil, fmt.Errorf("CartService.MergeCart get user: %w", err)
	}
	if err := s.repo.MergeCarts(ctx, guestCart.ID, userCart.ID); err != nil {
		return nil, fmt.Errorf("CartService.MergeCart: %w", err)
	}
	return s.buildResponse(ctx, userCart)
}

func (s *cartService) buildResponse(ctx context.Context, cart *model.Cart) (*model.CartResponse, error) {
	items, err := s.repo.GetCartItems(ctx, cart.ID)
	if err != nil {
		return nil, err
	}
	summary := model.CartSummary{}
	for _, item := range items {
		summary.TotalItems++
		summary.TotalQuantity += item.Quantity
		summary.TotalAmount += float64(item.Quantity) * item.UnitPrice
	}
	return &model.CartResponse{
		ID:        cart.ID,
		TenantID:  cart.TenantID,
		UserID:    cart.UserID,
		SessionID: cart.SessionID,
		Status:    cart.Status,
		Items:     items,
		Summary:   summary,
		CreatedAt: cart.CreatedAt,
		UpdatedAt: cart.UpdatedAt,
	}, nil
}
