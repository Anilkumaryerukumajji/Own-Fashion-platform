package repository

import (
	"context"
	"github.com/aurixya/fashion-platform/services/admin-service/internal/model"
	"gorm.io/gorm"
)

type AdminRepository interface {
	GetStats(ctx context.Context) (*model.DashboardStats, error)
	GetTenants(ctx context.Context, page, limit int) ([]*model.Tenant, int64, error)
	GetTenantByID(ctx context.Context, id string) (*model.Tenant, error)
	UpdateTenantStatus(ctx context.Context, id, status string) error
}

type adminRepo struct{ db *gorm.DB }

func NewAdminRepository(db *gorm.DB) AdminRepository {
	return &adminRepo{db: db}
}

func (r *adminRepo) GetStats(ctx context.Context) (*model.DashboardStats, error) {
	stats := &model.DashboardStats{}
	r.db.WithContext(ctx).Table("shared.tenants").Count(&stats.TotalTenants)
	r.db.WithContext(ctx).Table("shared.tenants").Where("status = ?", "active").Count(&stats.ActiveTenants)
	return stats, nil
}

func (r *adminRepo) GetTenants(ctx context.Context, page, limit int) ([]*model.Tenant, int64, error) {
	var tenants []*model.Tenant
	var total int64
	offset := (page - 1) * limit
	r.db.WithContext(ctx).Model(&model.Tenant{}).Count(&total)
	err := r.db.WithContext(ctx).Offset(offset).Limit(limit).Find(&tenants).Error
	return tenants, total, err
}

func (r *adminRepo) GetTenantByID(ctx context.Context, id string) (*model.Tenant, error) {
	var tenant model.Tenant
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&tenant).Error
	return &tenant, err
}

func (r *adminRepo) UpdateTenantStatus(ctx context.Context, id, status string) error {
	return r.db.WithContext(ctx).Model(&model.Tenant{}).Where("id = ?", id).Update("status", status).Error
}
