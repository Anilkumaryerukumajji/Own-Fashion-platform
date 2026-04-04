package service

import (
	"context"
	"github.com/aurixya/fashion-platform/services/admin-service/internal/model"
	"github.com/aurixya/fashion-platform/services/admin-service/internal/repository"
	"go.uber.org/zap"
)

type AdminService interface {
	GetStats(ctx context.Context) (*model.DashboardStats, error)
	GetTenants(ctx context.Context, page, limit int) ([]*model.Tenant, int64, error)
	GetTenantByID(ctx context.Context, id string) (*model.Tenant, error)
	UpdateTenantStatus(ctx context.Context, id, status string) error
}

type adminService struct {
	repo repository.AdminRepository
	log  *zap.Logger
}

func NewAdminService(repo repository.AdminRepository, log *zap.Logger) AdminService {
	return &adminService{repo: repo, log: log}
}

func (s *adminService) GetStats(ctx context.Context) (*model.DashboardStats, error) {
	return s.repo.GetStats(ctx)
}

func (s *adminService) GetTenants(ctx context.Context, page, limit int) ([]*model.Tenant, int64, error) {
	if page < 1 { page = 1 }
	if limit < 1 || limit > 100 { limit = 20 }
	return s.repo.GetTenants(ctx, page, limit)
}

func (s *adminService) GetTenantByID(ctx context.Context, id string) (*model.Tenant, error) {
	return s.repo.GetTenantByID(ctx, id)
}

func (s *adminService) UpdateTenantStatus(ctx context.Context, id, status string) error {
	return s.repo.UpdateTenantStatus(ctx, id, status)
}
