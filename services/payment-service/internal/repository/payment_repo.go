package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fashion-platform/payment-service/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PaymentRepository interface {
	CreatePayment(ctx context.Context, payment *model.Payment) error
	GetPaymentByID(ctx context.Context, paymentID uuid.UUID) (*model.Payment, error)
	GetPaymentByOrderID(ctx context.Context, orderID uuid.UUID) (*model.Payment, error)
	UpdatePayment(ctx context.Context, paymentID uuid.UUID, updates map[string]interface{}) error
	ListPayments(ctx context.Context, tenantID, userID uuid.UUID, limit, offset int) ([]model.Payment, int64, error)
	AddAttempt(ctx context.Context, attempt *model.PaymentAttempt) error
	GetAttempts(ctx context.Context, paymentID uuid.UUID) ([]model.PaymentAttempt, error)
}

type paymentRepo struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepo{db: db}
}

func (r *paymentRepo) CreatePayment(ctx context.Context, payment *model.Payment) error {
	if err := r.db.WithContext(ctx).Table("shared.payments").Create(payment).Error; err != nil {
		return fmt.Errorf("PaymentRepo.CreatePayment: %w", err)
	}
	return nil
}

func (r *paymentRepo) GetPaymentByID(ctx context.Context, paymentID uuid.UUID) (*model.Payment, error) {
	var payment model.Payment
	err := r.db.WithContext(ctx).Table("shared.payments").
		Where("id = ?", paymentID).First(&payment).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("PaymentRepo.GetPaymentByID: %w", err)
	}
	return &payment, nil
}

func (r *paymentRepo) GetPaymentByOrderID(ctx context.Context, orderID uuid.UUID) (*model.Payment, error) {
	var payment model.Payment
	err := r.db.WithContext(ctx).Table("shared.payments").
		Where("order_id = ?", orderID).
		Order("created_at DESC").
		First(&payment).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("PaymentRepo.GetPaymentByOrderID: %w", err)
	}
	return &payment, nil
}

func (r *paymentRepo) UpdatePayment(ctx context.Context, paymentID uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now()
	return r.db.WithContext(ctx).Table("shared.payments").
		Where("id = ?", paymentID).
		Updates(updates).Error
}

func (r *paymentRepo) ListPayments(ctx context.Context, tenantID, userID uuid.UUID, limit, offset int) ([]model.Payment, int64, error) {
	query := r.db.WithContext(ctx).Table("shared.payments").
		Where("tenant_id = ? AND user_id = ?", tenantID, userID)
	var total int64
	query.Count(&total)
	var payments []model.Payment
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&payments).Error; err != nil {
		return nil, 0, fmt.Errorf("PaymentRepo.ListPayments: %w", err)
	}
	return payments, total, nil
}

func (r *paymentRepo) AddAttempt(ctx context.Context, attempt *model.PaymentAttempt) error {
	if err := r.db.WithContext(ctx).Table("shared.payment_attempts").Create(attempt).Error; err != nil {
		return fmt.Errorf("PaymentRepo.AddAttempt: %w", err)
	}
	return nil
}

func (r *paymentRepo) GetAttempts(ctx context.Context, paymentID uuid.UUID) ([]model.PaymentAttempt, error) {
	var attempts []model.PaymentAttempt
	if err := r.db.WithContext(ctx).Table("shared.payment_attempts").
		Where("payment_id = ?", paymentID).
		Order("created_at ASC").
		Find(&attempts).Error; err != nil {
		return nil, fmt.Errorf("PaymentRepo.GetAttempts: %w", err)
	}
	return attempts, nil
}
