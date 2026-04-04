package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	domainerrors "github.com/fashion-platform/shared/errors"
	"github.com/fashion-platform/tenant-service/internal/model"
	"github.com/fashion-platform/tenant-service/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type TenantService interface {
	Create(ctx context.Context, req *model.CreateTenantRequest) (*model.Tenant, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error)
	GetByDomain(ctx context.Context, domain string) (*model.Tenant, error)
	List(ctx context.Context, page, limit int) ([]*model.Tenant, int64, error)
	Update(ctx context.Context, id uuid.UUID, req *model.UpdateTenantRequest) (*model.Tenant, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type tenantService struct {
	repo   repository.TenantRepository
	logger *zap.Logger
}

func NewTenantService(repo repository.TenantRepository, logger *zap.Logger) TenantService {
	return &tenantService{repo: repo, logger: logger}
}

func (s *tenantService) Create(ctx context.Context, req *model.CreateTenantRequest) (*model.Tenant, error) {
	// Check domain uniqueness
	existing, err := s.repo.GetByDomain(ctx, req.Domain)
	if err != nil {
		return nil, fmt.Errorf("TenantService.Create: %w", err)
	}
	if existing != nil {
		return nil, &domainerrors.ConflictError{
			Resource: "tenant",
			Field:    "domain",
			Value:    req.Domain,
		}
	}

	planType := req.PlanType
	if planType == "" {
		planType = "starter"
	}

	t := &model.Tenant{
		ID:         uuid.New(),
		BrandName:  req.BrandName,
		Domain:     strings.ToLower(req.Domain),
		SchemaName: strings.ToLower(req.SchemaName),
		PlanType:   planType,
		Status:     "active",
		Config:     []byte("{}"),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := s.repo.Create(ctx, t); err != nil {
		return nil, fmt.Errorf("TenantService.Create: %w", err)
	}

	s.logger.Info("tenant_created",
		zap.String("tenant_id", t.ID.String()),
		zap.String("domain", t.Domain),
		zap.String("brand_name", t.BrandName),
	)

	return t, nil
}

func (s *tenantService) GetByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error) {
	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("TenantService.GetByID: %w", err)
	}
	if t == nil {
		return nil, &domainerrors.NotFoundError{Resource: "tenant", ID: id.String()}
	}
	return t, nil
}

func (s *tenantService) GetByDomain(ctx context.Context, domain string) (*model.Tenant, error) {
	t, err := s.repo.GetByDomain(ctx, domain)
	if err != nil {
		return nil, fmt.Errorf("TenantService.GetByDomain: %w", err)
	}
	if t == nil {
		return nil, &domainerrors.NotFoundError{Resource: "tenant", ID: domain}
	}
	return t, nil
}

func (s *tenantService) List(ctx context.Context, page, limit int) ([]*model.Tenant, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.repo.List(ctx, page, limit)
}

func (s *tenantService) Update(ctx context.Context, id uuid.UUID, req *model.UpdateTenantRequest) (*model.Tenant, error) {
	t, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.BrandName != "" {
		t.BrandName = req.BrandName
	}
	if req.PlanType != "" {
		t.PlanType = req.PlanType
	}
	if req.Status != "" {
		t.Status = req.Status
	}
	t.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, t); err != nil {
		return nil, fmt.Errorf("TenantService.Update: %w", err)
	}

	s.logger.Info("tenant_updated",
		zap.String("tenant_id", id.String()),
	)

	return t, nil
}

func (s *tenantService) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := s.GetByID(ctx, id); err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("TenantService.Delete: %w", err)
	}
	s.logger.Info("tenant_deleted", zap.String("tenant_id", id.String()))
	return nil
}
