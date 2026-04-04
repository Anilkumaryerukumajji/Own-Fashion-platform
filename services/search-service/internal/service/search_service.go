package service

import (
	"context"
	"fmt"
	"time"

	"github.com/fashion-platform/search-service/internal/model"
	"github.com/fashion-platform/search-service/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SearchService interface {
	IndexProduct(ctx context.Context, tenantID uuid.UUID, req *model.IndexProductRequest) error
	DeleteProduct(ctx context.Context, tenantID uuid.UUID, productID string) error
	Search(ctx context.Context, tenantID uuid.UUID, req *model.SearchRequest) (*model.SearchResponse, error)
	Suggest(ctx context.Context, tenantID uuid.UUID, req *model.SuggestRequest) (*model.SuggestResponse, error)
	EnsureIndex(ctx context.Context, tenantID uuid.UUID) error
}

type searchService struct {
	repo repository.SearchRepository
	log  *zap.Logger
}

func NewSearchService(repo repository.SearchRepository, log *zap.Logger) SearchService {
	return &searchService{repo: repo, log: log}
}

func (s *searchService) EnsureIndex(ctx context.Context, tenantID uuid.UUID) error {
	return s.repo.EnsureIndex(ctx, tenantID)
}

func (s *searchService) IndexProduct(ctx context.Context, tenantID uuid.UUID, req *model.IndexProductRequest) error {
	if err := s.repo.EnsureIndex(ctx, tenantID); err != nil {
		return fmt.Errorf("SearchService.IndexProduct ensure: %w", err)
	}
	currency := req.Currency
	if currency == "" {
		currency = "INR"
	}
	doc := &model.ProductDocument{
		ID:          req.ID,
		TenantID:    tenantID.String(),
		Name:        req.Name,
		Description: req.Description,
		Brand:       req.Brand,
		Category:    req.Category,
		Tags:        req.Tags,
		Price:       req.Price,
		SalePrice:   req.SalePrice,
		Currency:    currency,
		InStock:     req.InStock,
		Rating:      req.Rating,
		ReviewCount: req.ReviewCount,
		ImageURL:    req.ImageURL,
		IsActive:    true,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}
	if doc.Tags == nil {
		doc.Tags = []string{}
	}
	return s.repo.IndexProduct(ctx, tenantID, doc)
}

func (s *searchService) DeleteProduct(ctx context.Context, tenantID uuid.UUID, productID string) error {
	return s.repo.DeleteProduct(ctx, tenantID, productID)
}

func (s *searchService) Search(ctx context.Context, tenantID uuid.UUID, req *model.SearchRequest) (*model.SearchResponse, error) {
	if err := s.repo.EnsureIndex(ctx, tenantID); err != nil {
		s.log.Warn("ensure_index_failed", zap.Error(err))
	}
	if req.Limit <= 0 {
		req.Limit = 20
	}
	result, err := s.repo.Search(ctx, tenantID, req)
	if err != nil {
		return nil, fmt.Errorf("SearchService.Search: %w", err)
	}
	return result, nil
}

func (s *searchService) Suggest(ctx context.Context, tenantID uuid.UUID, req *model.SuggestRequest) (*model.SuggestResponse, error) {
	if req.Size <= 0 {
		req.Size = 5
	}
	result, err := s.repo.Suggest(ctx, tenantID, req)
	if err != nil {
		return nil, fmt.Errorf("SearchService.Suggest: %w", err)
	}
	return result, nil
}
