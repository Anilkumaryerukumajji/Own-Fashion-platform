package service

import (
	"context"
	"fmt"
	"time"

	"github.com/fashion-platform/order-service/internal/model"
	"github.com/fashion-platform/order-service/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type OrderService interface {
	CreateOrder(ctx context.Context, tenantID, userID uuid.UUID, req *model.CreateOrderRequest) (*model.OrderResponse, error)
	GetOrder(ctx context.Context, tenantID uuid.UUID, orderID uuid.UUID) (*model.OrderResponse, error)
	GetOrderByNumber(ctx context.Context, tenantID uuid.UUID, orderNumber string) (*model.OrderResponse, error)
	ListOrders(ctx context.Context, tenantID, userID uuid.UUID, status string, limit, offset int) ([]model.Order, int64, error)
	UpdateStatus(ctx context.Context, tenantID uuid.UUID, orderID uuid.UUID, req *model.UpdateStatusRequest) (*model.OrderResponse, error)
	CancelOrder(ctx context.Context, tenantID uuid.UUID, orderID uuid.UUID, req *model.CancelOrderRequest) (*model.OrderResponse, error)
}

type orderService struct {
	repo repository.OrderRepository
	log  *zap.Logger
}

func NewOrderService(repo repository.OrderRepository, log *zap.Logger) OrderService {
	return &orderService{repo: repo, log: log}
}

func (s *orderService) CreateOrder(ctx context.Context, tenantID, userID uuid.UUID, req *model.CreateOrderRequest) (*model.OrderResponse, error) {
	items := make([]model.OrderItem, 0, len(req.Items))
	subTotal := 0.0
	for _, item := range req.Items {
		productID, _ := uuid.Parse(item.ProductID)
		variantID, _ := uuid.Parse(item.VariantID)
		totalPrice := float64(item.Quantity) * item.UnitPrice
		subTotal += totalPrice
		items = append(items, model.OrderItem{
			ID:          uuid.New(),
			TenantID:    tenantID,
			ProductID:   productID,
			VariantID:   variantID,
			ProductName: item.ProductName,
			VariantName: item.VariantName,
			SKU:         item.SKU,
			Quantity:    item.Quantity,
			UnitPrice:   item.UnitPrice,
			TotalPrice:  totalPrice,
			CreatedAt:   time.Now(),
		})
	}
	totalAmount := subTotal + req.TaxAmount + req.ShippingAmount
	order := &model.Order{
		ID:             uuid.New(),
		TenantID:       tenantID,
		UserID:         userID,
		OrderNumber:    generateOrderNumber(),
		Status:         model.StatusPending,
		SubTotal:       subTotal,
		DiscountAmount: 0,
		TaxAmount:      req.TaxAmount,
		ShippingAmount: req.ShippingAmount,
		TotalAmount:    totalAmount,
		Currency:       "INR",
		DiscountCode:   req.DiscountCode,
		Notes:          req.Notes,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	for i := range items {
		items[i].OrderID = order.ID
	}
	addresses := make([]model.OrderAddress, 0, 2)
	shipping := buildAddress(order.ID, "shipping", &req.ShippingAddress)
	addresses = append(addresses, shipping)
	if req.BillingAddress != nil {
		billing := buildAddress(order.ID, "billing", req.BillingAddress)
		addresses = append(addresses, billing)
	}
	if err := s.repo.CreateOrder(ctx, order, items, addresses); err != nil {
		return nil, fmt.Errorf("OrderService.CreateOrder: %w", err)
	}
	return s.buildResponse(ctx, order)
}

func (s *orderService) GetOrder(ctx context.Context, tenantID uuid.UUID, orderID uuid.UUID) (*model.OrderResponse, error) {
	order, err := s.repo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("OrderService.GetOrder: %w", err)
	}
	if order == nil || order.TenantID != tenantID {
		return nil, nil
	}
	return s.buildResponse(ctx, order)
}

func (s *orderService) GetOrderByNumber(ctx context.Context, tenantID uuid.UUID, orderNumber string) (*model.OrderResponse, error) {
	order, err := s.repo.GetOrderByNumber(ctx, tenantID, orderNumber)
	if err != nil {
		return nil, fmt.Errorf("OrderService.GetOrderByNumber: %w", err)
	}
	if order == nil {
		return nil, nil
	}
	return s.buildResponse(ctx, order)
}

func (s *orderService) ListOrders(ctx context.Context, tenantID, userID uuid.UUID, status string, limit, offset int) ([]model.Order, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.repo.ListOrders(ctx, tenantID, userID, status, limit, offset)
}

func (s *orderService) UpdateStatus(ctx context.Context, tenantID uuid.UUID, orderID uuid.UUID, req *model.UpdateStatusRequest) (*model.OrderResponse, error) {
	order, err := s.repo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("OrderService.UpdateStatus: %w", err)
	}
	if order == nil || order.TenantID != tenantID {
		return nil, fmt.Errorf("order not found")
	}
	if err := s.repo.UpdateOrderStatus(ctx, orderID, req.Status, req.Comment); err != nil {
		return nil, fmt.Errorf("OrderService.UpdateStatus: %w", err)
	}
	order.Status = req.Status
	return s.buildResponse(ctx, order)
}

func (s *orderService) CancelOrder(ctx context.Context, tenantID uuid.UUID, orderID uuid.UUID, req *model.CancelOrderRequest) (*model.OrderResponse, error) {
	order, err := s.repo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("OrderService.CancelOrder: %w", err)
	}
	if order == nil || order.TenantID != tenantID {
		return nil, fmt.Errorf("order not found")
	}
	if order.Status == model.StatusCancelled {
		return nil, fmt.Errorf("order is already cancelled")
	}
	if order.Status == model.StatusDelivered {
		return nil, fmt.Errorf("cannot cancel a delivered order")
	}
	if err := s.repo.CancelOrder(ctx, orderID, req.Reason); err != nil {
		return nil, fmt.Errorf("OrderService.CancelOrder: %w", err)
	}
	order.Status = model.StatusCancelled
	return s.buildResponse(ctx, order)
}

func (s *orderService) buildResponse(ctx context.Context, order *model.Order) (*model.OrderResponse, error) {
	items, _ := s.repo.GetOrderItems(ctx, order.ID)
	addresses, _ := s.repo.GetOrderAddresses(ctx, order.ID)
	history, _ := s.repo.GetStatusHistory(ctx, order.ID)
	resp := &model.OrderResponse{
		ID:             order.ID,
		TenantID:       order.TenantID,
		UserID:         order.UserID,
		OrderNumber:    order.OrderNumber,
		Status:         order.Status,
		Items:          items,
		StatusHistory:  history,
		SubTotal:       order.SubTotal,
		DiscountAmount: order.DiscountAmount,
		TaxAmount:      order.TaxAmount,
		ShippingAmount: order.ShippingAmount,
		TotalAmount:    order.TotalAmount,
		Currency:       order.Currency,
		DiscountCode:   order.DiscountCode,
		Notes:          order.Notes,
		CreatedAt:      order.CreatedAt,
		UpdatedAt:      order.UpdatedAt,
		CancelledAt:    order.CancelledAt,
	}
	for i := range addresses {
		if addresses[i].Type == "shipping" {
			resp.ShippingAddress = &addresses[i]
		} else if addresses[i].Type == "billing" {
			resp.BillingAddress = &addresses[i]
		}
	}
	return resp, nil
}

func buildAddress(orderID uuid.UUID, addrType string, input *model.AddressInput) model.OrderAddress {
	country := input.Country
	if country == "" {
		country = "IN"
	}
	return model.OrderAddress{
		ID:           uuid.New(),
		OrderID:      orderID,
		Type:         addrType,
		FullName:     input.FullName,
		Phone:        input.Phone,
		AddressLine1: input.AddressLine1,
		AddressLine2: input.AddressLine2,
		City:         input.City,
		State:        input.State,
		PostalCode:   input.PostalCode,
		Country:      country,
	}
}

func generateOrderNumber() string {
	return fmt.Sprintf("ORD-%d", time.Now().UnixMilli())
}
