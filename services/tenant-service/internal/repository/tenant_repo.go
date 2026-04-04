package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/fashion-platform/tenant-service/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TenantRepository interface {
	Create(ctx context.Context, t *model.Tenant) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error)
	GetByDomain(ctx context.Context, domain string) (*model.Tenant, error)
	List(ctx context.Context, page, limit int) ([]*model.Tenant, int64, error)
	Update(ctx context.Context, t *model.Tenant) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type tenantRepo struct {
	db *gorm.DB
}

func NewTenantRepository(db *gorm.DB) TenantRepository {
	return &tenantRepo{db: db}
}

func (r *tenantRepo) Create(ctx context.Context, t *model.Tenant) error {
	result := r.db.WithContext(ctx).
		Table("shared.tenants").
		Create(t)
	if result.Error != nil {
		return fmt.Errorf("TenantRepo.Create: %w", result.Error)
	}
	return nil
}

func (r *tenantRepo) GetByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error) {
	var t model.Tenant
	err := r.db.WithContext(ctx).
		Table("shared.tenants").
		Where("id = ? AND deleted_at IS NULL", id).
		First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("TenantRepo.GetByID: %w", err)
	}
	return &t, nil
}

func (r *tenantRepo) GetByDomain(ctx context.Context, domain string) (*model.Tenant, error) {
	var t model.Tenant
	err := r.db.WithContext(ctx).
		Table("shared.tenants").
		Where("domain = ? AND deleted_at IS NULL", domain).
		First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("TenantRepo.GetByDomain: %w", err)
	}
	return &t, nil
}

func (r *tenantRepo) List(ctx context.Context, page, limit int) ([]*model.Tenant, int64, error) {
	var tenants []*model.Tenant
	var total int64

	offset := (page - 1) * limit

	if err := r.db.WithContext(ctx).
		Table("shared.tenants").
		Where("deleted_at IS NULL").
		Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("TenantRepo.List count: %w", err)
	}

	if err := r.db.WithContext(ctx).
		Table("shared.tenants").
		Where("deleted_at IS NULL").
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&tenants).Error; err != nil {
		return nil, 0, fmt.Errorf("TenantRepo.List: %w", err)
	}

	return tenants, total, nil
}

func (r *tenantRepo) Update(ctx context.Context, t *model.Tenant) error {
	result := r.db.WithContext(ctx).
		Table("shared.tenants").
		Where("id = ? AND deleted_at IS NULL", t.ID).
		Updates(t)
	if result.Error != nil {
		return fmt.Errorf("TenantRepo.Update: %w", result.Error)
	}
	return nil
}

func (r *tenantRepo) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Table("shared.tenants").
		Where("id = ? AND deleted_at IS NULL", id).
		Update("deleted_at", "NOW()")
	if result.Error != nil {
		return fmt.Errorf("TenantRepo.Delete: %w", result.Error)
	}
	return nil
}