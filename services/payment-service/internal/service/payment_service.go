package service

import (
	"context"
	"fmt"
	"time"

	"github.com/fashion-platform/payment-service/internal/model"
	"github.com/fashion-platform/payment-service/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type PaymentService interface {
	InitiatePayment(ctx context.Context, tenantID, userID uuid.UUID, req *model.InitiatePaymentRequest) (*model.PaymentResponse, error)
	ConfirmPayment(ctx context.Context, tenantID uuid.UUID, paymentID uuid.UUID, req *model.ConfirmPaymentRequest) (*model.PaymentResponse, error)
	GetPayment(ctx context.Context, tenantID uuid.UUID, paymentID uuid.UUID) (*model.PaymentResponse, error)
	GetPaymentByOrder(ctx context.Context, tenantID uuid.UUID, orderID uuid.UUID) (*model.PaymentResponse, error)
	ListPayments(ctx context.Context, tenantID, userID uuid.UUID, limit, offset int) ([]model.Payment, int64, error)
	RefundPayment(ctx context.Context, tenantID uuid.UUID, paymentID uuid.UUID, req *model.RefundPaymentRequest) (*model.PaymentResponse, error)
	CancelPayment(ctx context.Context, tenantID uuid.UUID, paymentID uuid.UUID) (*model.PaymentResponse, error)
}

type paymentService struct {
	repo repository.PaymentRepository
	log  *zap.Logger
}

func NewPaymentService(repo repository.PaymentRepository, log *zap.Logger) PaymentService {
	return &paymentService{repo: repo, log: log}
}

func (s *paymentService) InitiatePayment(ctx context.Context, tenantID, userID uuid.UUID, req *model.InitiatePaymentRequest) (*model.PaymentResponse, error) {
	orderID, _ := uuid.Parse(req.OrderID)
	currency := req.Currency
	if currency == "" {
		currency = "INR"
	}
	gatewayOrderID := fmt.Sprintf("gw_order_%s", uuid.New().String()[:8])
	payment := &model.Payment{
		ID:              uuid.New(),
		TenantID:        tenantID,
		OrderID:         orderID,
		UserID:          userID,
		Amount:          req.Amount,
		Currency:        currency,
		Method:          req.Method,
		Status:          model.PaymentStatusPending,
		GatewayProvider: "razorpay",
		GatewayOrderID:  gatewayOrderID,
		Metadata:        req.Metadata,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	if req.Method == model.MethodCOD {
		payment.Status = model.PaymentStatusSuccess
		now := time.Now()
		payment.PaidAt = &now
		payment.GatewayPaymentID = fmt.Sprintf("cod_%s", uuid.New().String()[:8])
	}
	if err := s.repo.CreatePayment(ctx, payment); err != nil {
		return nil, fmt.Errorf("PaymentService.InitiatePayment: %w", err)
	}
	attempt := &model.PaymentAttempt{
		ID:        uuid.New(),
		PaymentID: payment.ID,
		Status:    payment.Status,
		CreatedAt: time.Now(),
	}
	_ = s.repo.AddAttempt(ctx, attempt)
	return s.buildResponse(ctx, payment)
}

func (s *paymentService) ConfirmPayment(ctx context.Context, tenantID uuid.UUID, paymentID uuid.UUID, req *model.ConfirmPaymentRequest) (*model.PaymentResponse, error) {
	payment, err := s.repo.GetPaymentByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("PaymentService.ConfirmPayment: %w", err)
	}
	if payment == nil || payment.TenantID != tenantID {
		return nil, fmt.Errorf("payment not found")
	}
	if payment.Status != model.PaymentStatusPending {
		return nil, fmt.Errorf("payment is not in pending state, current status: %s", payment.Status)
	}
	now := time.Now()
	updates := map[string]interface{}{
		"status":             model.PaymentStatusSuccess,
		"gateway_payment_id": req.GatewayPaymentID,
		"gateway_signature":  req.GatewaySignature,
		"paid_at":            now,
	}
	if err := s.repo.UpdatePayment(ctx, paymentID, updates); err != nil {
		return nil, fmt.Errorf("PaymentService.ConfirmPayment update: %w", err)
	}
	attempt := &model.PaymentAttempt{
		ID:        uuid.New(),
		PaymentID: paymentID,
		Status:    model.PaymentStatusSuccess,
		CreatedAt: now,
	}
	_ = s.repo.AddAttempt(ctx, attempt)
	payment.Status = model.PaymentStatusSuccess
	payment.GatewayPaymentID = req.GatewayPaymentID
	payment.PaidAt = &now
	return s.buildResponse(ctx, payment)
}

func (s *paymentService) GetPayment(ctx context.Context, tenantID uuid.UUID, paymentID uuid.UUID) (*model.PaymentResponse, error) {
	payment, err := s.repo.GetPaymentByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("PaymentService.GetPayment: %w", err)
	}
	if payment == nil || payment.TenantID != tenantID {
		return nil, nil
	}
	return s.buildResponse(ctx, payment)
}

func (s *paymentService) GetPaymentByOrder(ctx context.Context, tenantID uuid.UUID, orderID uuid.UUID) (*model.PaymentResponse, error) {
	payment, err := s.repo.GetPaymentByOrderID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("PaymentService.GetPaymentByOrder: %w", err)
	}
	if payment == nil || payment.TenantID != tenantID {
		return nil, nil
	}
	return s.buildResponse(ctx, payment)
}

func (s *paymentService) ListPayments(ctx context.Context, tenantID, userID uuid.UUID, limit, offset int) ([]model.Payment, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.repo.ListPayments(ctx, tenantID, userID, limit, offset)
}

func (s *paymentService) RefundPayment(ctx context.Context, tenantID uuid.UUID, paymentID uuid.UUID, req *model.RefundPaymentRequest) (*model.PaymentResponse, error) {
	payment, err := s.repo.GetPaymentByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("PaymentService.RefundPayment: %w", err)
	}
	if payment == nil || payment.TenantID != tenantID {
		return nil, fmt.Errorf("payment not found")
	}
	if payment.Status != model.PaymentStatusSuccess {
		return nil, fmt.Errorf("only successful payments can be refunded")
	}
	if req.Amount > payment.Amount {
		return nil, fmt.Errorf("refund amount %.2f exceeds payment amount %.2f", req.Amount, payment.Amount)
	}
	now := time.Now()
	refundID := fmt.Sprintf("rfnd_%s", uuid.New().String()[:8])
	updates := map[string]interface{}{
		"status":        model.PaymentStatusRefunded,
		"refund_id":     refundID,
		"refund_amount": req.Amount,
		"refunded_at":   now,
	}
	if err := s.repo.UpdatePayment(ctx, paymentID, updates); err != nil {
		return nil, fmt.Errorf("PaymentService.RefundPayment update: %w", err)
	}
	attempt := &model.PaymentAttempt{
		ID:        uuid.New(),
		PaymentID: paymentID,
		Status:    model.PaymentStatusRefunded,
		ErrorMsg:  req.Reason,
		CreatedAt: now,
	}
	_ = s.repo.AddAttempt(ctx, attempt)
	payment.Status = model.PaymentStatusRefunded
	payment.RefundID = refundID
	payment.RefundAmount = req.Amount
	payment.RefundedAt = &now
	return s.buildResponse(ctx, payment)
}

func (s *paymentService) CancelPayment(ctx context.Context, tenantID uuid.UUID, paymentID uuid.UUID) (*model.PaymentResponse, error) {
	payment, err := s.repo.GetPaymentByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("PaymentService.CancelPayment: %w", err)
	}
	if payment == nil || payment.TenantID != tenantID {
		return nil, fmt.Errorf("payment not found")
	}
	if payment.Status != model.PaymentStatusPending {
		return nil, fmt.Errorf("only pending payments can be cancelled")
	}
	updates := map[string]interface{}{"status": model.PaymentStatusCancelled}
	if err := s.repo.UpdatePayment(ctx, paymentID, updates); err != nil {
		return nil, fmt.Errorf("PaymentService.CancelPayment: %w", err)
	}
	attempt := &model.PaymentAttempt{
		ID:        uuid.New(),
		PaymentID: paymentID,
		Status:    model.PaymentStatusCancelled,
		CreatedAt: time.Now(),
	}
	_ = s.repo.AddAttempt(ctx, attempt)
	payment.Status = model.PaymentStatusCancelled
	return s.buildResponse(ctx, payment)
}

func (s *paymentService) buildResponse(ctx context.Context, payment *model.Payment) (*model.PaymentResponse, error) {
	attempts, _ := s.repo.GetAttempts(ctx, payment.ID)
	return &model.PaymentResponse{
		ID:               payment.ID,
		TenantID:         payment.TenantID,
		OrderID:          payment.OrderID,
		UserID:           payment.UserID,
		Amount:           payment.Amount,
		Currency:         payment.Currency,
		Method:           payment.Method,
		Status:           payment.Status,
		GatewayProvider:  payment.GatewayProvider,
		GatewayOrderID:   payment.GatewayOrderID,
		GatewayPaymentID: payment.GatewayPaymentID,
		FailureReason:    payment.FailureReason,
		RefundID:         payment.RefundID,
		RefundAmount:     payment.RefundAmount,
		Attempts:         attempts,
		CreatedAt:        payment.CreatedAt,
		UpdatedAt:        payment.UpdatedAt,
		PaidAt:           payment.PaidAt,
		RefundedAt:       payment.RefundedAt,
	}, nil
}
