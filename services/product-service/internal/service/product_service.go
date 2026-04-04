package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	domainerrors "github.com/fashion-platform/shared/errors"
	"github.com/fashion-platform/product-service/internal/event"
	"github.com/fashion-platform/product-service/internal/model"
	"github.com/fashion-platform/product-service/internal/repository"
	"github.com/fashion-platform/product-service/internal/search"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ProductService interface {
	CreateCategory(ctx context.Context, tenantID uuid.UUID, req *model.CreateCategoryRequest) (*model.Category, error)
	ListCategories(ctx context.Context, tenantID uuid.UUID) ([]*model.Category, error)
	CreateProduct(ctx context.Context, tenantID uuid.UUID, req *model.CreateProductRequest) (*model.Product, error)
	GetProduct(ctx context.Context, id, tenantID uuid.UUID) (*model.Product, error)
	ListProducts(ctx context.Context, tenantID uuid.UUID, page, limit int, status string) ([]*model.Product, int64, error)
	UpdateProduct(ctx context.Context, id, tenantID uuid.UUID, req *model.UpdateProductRequest) (*model.Product, error)
	DeleteProduct(ctx context.Context, id, tenantID uuid.UUID) error
	CreateVariant(ctx context.Context, productID, tenantID uuid.UUID, req *model.CreateVariantRequest) (*model.Variant, error)
	ListVariants(ctx context.Context, productID, tenantID uuid.UUID) ([]*model.Variant, error)
}

type productService struct {
	repo     repository.ProductRepository
	producer *event.Producer
	esClient *search.ESClient
	logger   *zap.Logger
}

func NewProductService(
	repo repository.ProductRepository,
	producer *event.Producer,
	esClient *search.ESClient,
	logger *zap.Logger,
) ProductService {
	return &productService{
		repo:     repo,
		producer: producer,
		esClient: esClient,
		logger:   logger,
	}
}

func (s *productService) CreateCategory(ctx context.Context, tenantID uuid.UUID, req *model.CreateCategoryRequest) (*model.Category, error) {
	var parentID *uuid.UUID
	if req.ParentID != nil {
		pid, err := uuid.Parse(*req.ParentID)
		if err != nil {
			return nil, &domainerrors.ValidationError{Fields: map[string]string{"parent_id": "invalid uuid"}}
		}
		parentID = &pid
	}

	cat := &model.Category{
		ID:          uuid.New(),
		TenantID:    tenantID,
		ParentID:    parentID,
		Name:        req.Name,
		Slug:        strings.ToLower(req.Slug),
		Description: req.Description,
		ImageURL:    req.ImageURL,
		IsActive:    true,
		SortOrder:   req.SortOrder,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.CreateCategory(ctx, cat); err != nil {
		return nil, fmt.Errorf("ProductService.CreateCategory: %w", err)
	}

	s.logger.Info("category_created",
		zap.String("category_id", cat.ID.String()),
		zap.String("tenant_id", tenantID.String()),
	)
	return cat, nil
}

func (s *productService) ListCategories(ctx context.Context, tenantID uuid.UUID) ([]*model.Category, error) {
	return s.repo.ListCategories(ctx, tenantID)
}

func (s *productService) CreateProduct(ctx context.Context, tenantID uuid.UUID, req *model.CreateProductRequest) (*model.Product, error) {
	// Check slug uniqueness
	existing, err := s.repo.GetProductBySlug(ctx, req.Slug, tenantID)
	if err != nil {
		return nil, fmt.Errorf("ProductService.CreateProduct: %w", err)
	}
	if existing != nil {
		return nil, &domainerrors.ConflictError{Resource: "product", Field: "slug", Value: req.Slug}
	}

	status := req.Status
	if status == "" {
		status = "draft"
	}

	tags := req.Tags
	if tags == nil {
		tags = []string{}
	}

	var categoryID *uuid.UUID
	if req.CategoryID != nil {
		cid, err := uuid.Parse(*req.CategoryID)
		if err != nil {
			return nil, &domainerrors.ValidationError{Fields: map[string]string{"category_id": "invalid uuid"}}
		}
		categoryID = &cid
	}

	p := &model.Product{
		ID:          uuid.New(),
		TenantID:    tenantID,
		CategoryID:  categoryID,
		Name:        req.Name,
		Slug:        strings.ToLower(req.Slug),
		Description: req.Description,
		Brand:       req.Brand,
		Status:      status,
		Attributes:  []byte("{}"),
		Tags:        tags,
		Images:      []byte("[]"),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.CreateProduct(ctx, p); err != nil {
		return nil, fmt.Errorf("ProductService.CreateProduct: %w", err)
	}

	// Kafka + ES — non-blocking
	go func() {
		_ = s.producer.Publish(context.Background(), "product.created", model.ProductEvent{
			EventType: "product.created",
			ProductID: p.ID.String(),
			TenantID:  p.TenantID.String(),
			Name:      p.Name,
			Slug:      p.Slug,
			Brand:     p.Brand,
			Status:    p.Status,
			Tags:      p.Tags,
			Timestamp: time.Now(),
		})

		desc := ""
		if p.Description != nil {
			desc = *p.Description
		}
		brand := ""
		if p.Brand != nil {
			brand = *p.Brand
		}
		_ = s.esClient.IndexProduct(context.Background(), tenantID.String(), search.ProductDoc{
			ID:          p.ID.String(),
			TenantID:    p.TenantID.String(),
			Name:        p.Name,
			Slug:        p.Slug,
			Description: desc,
			Brand:       brand,
			Status:      p.Status,
			Tags:        p.Tags,
			UpdatedAt:   p.UpdatedAt.Format(time.RFC3339),
		})
	}()

	s.logger.Info("product_created",
		zap.String("product_id", p.ID.String()),
		zap.String("tenant_id", tenantID.String()),
	)
	return p, nil
}

func (s *productService) GetProduct(ctx context.Context, id, tenantID uuid.UUID) (*model.Product, error) {
	p, err := s.repo.GetProductByID(ctx, id, tenantID)
	if err != nil {
		return nil, fmt.Errorf("ProductService.GetProduct: %w", err)
	}
	if p == nil {
		return nil, &domainerrors.NotFoundError{Resource: "product", ID: id.String()}
	}

	// Load variants
	variants, err := s.repo.ListVariants(ctx, p.ID)
	if err == nil {
		p.Variants = make([]model.Variant, len(variants))
		for i, v := range variants {
			p.Variants[i] = *v
		}
	}
	return p, nil
}

func (s *productService) ListProducts(ctx context.Context, tenantID uuid.UUID, page, limit int, status string) ([]*model.Product, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.repo.ListProducts(ctx, tenantID, page, limit, status)
}

func (s *productService) UpdateProduct(ctx context.Context, id, tenantID uuid.UUID, req *model.UpdateProductRequest) (*model.Product, error) {
	p, err := s.repo.GetProductByID(ctx, id, tenantID)
	if err != nil {
		return nil, fmt.Errorf("ProductService.UpdateProduct: %w", err)
	}
	if p == nil {
		return nil, &domainerrors.NotFoundError{Resource: "product", ID: id.String()}
	}

	if req.Name != nil {
		p.Name = *req.Name
	}
	if req.Description != nil {
		p.Description = req.Description
	}
	if req.Brand != nil {
		p.Brand = req.Brand
	}
	if req.Status != nil {
		p.Status = *req.Status
	}
	if req.Tags != nil {
		p.Tags = req.Tags
	}
	p.UpdatedAt = time.Now()

	if err := s.repo.UpdateProduct(ctx, p); err != nil {
		return nil, fmt.Errorf("ProductService.UpdateProduct: %w", err)
	}

	go func() {
		_ = s.producer.Publish(context.Background(), "product.updated", model.ProductEvent{
			EventType: "product.updated",
			ProductID: p.ID.String(),
			TenantID:  p.TenantID.String(),
			Name:      p.Name,
			Slug:      p.Slug,
			Brand:     p.Brand,
			Status:    p.Status,
			Tags:      p.Tags,
			Timestamp: time.Now(),
		})
	}()

	s.logger.Info("product_updated", zap.String("product_id", p.ID.String()))
	return p, nil
}

func (s *productService) DeleteProduct(ctx context.Context, id, tenantID uuid.UUID) error {
	p, err := s.repo.GetProductByID(ctx, id, tenantID)
	if err != nil {
		return fmt.Errorf("ProductService.DeleteProduct: %w", err)
	}
	if p == nil {
		return &domainerrors.NotFoundError{Resource: "product", ID: id.String()}
	}

	if err := s.repo.DeleteProduct(ctx, id, tenantID); err != nil {
		return fmt.Errorf("ProductService.DeleteProduct: %w", err)
	}

	go func() {
		_ = s.esClient.DeleteProduct(context.Background(), tenantID.String(), id.String())
	}()

	s.logger.Info("product_deleted", zap.String("product_id", id.String()))
	return nil
}

func (s *productService) CreateVariant(ctx context.Context, productID, tenantID uuid.UUID, req *model.CreateVariantRequest) (*model.Variant, error) {
	// Check product exists and belongs to tenant
	p, err := s.repo.GetProductByID(ctx, productID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("ProductService.CreateVariant: %w", err)
	}
	if p == nil {
		return nil, &domainerrors.NotFoundError{Resource: "product", ID: productID.String()}
	}

	// Check SKU uniqueness
	existing, err := s.repo.GetVariantBySKU(ctx, req.SKU, tenantID)
	if err != nil {
		return nil, fmt.Errorf("ProductService.CreateVariant: %w", err)
	}
	if existing != nil {
		return nil, &domainerrors.ConflictError{Resource: "variant", Field: "sku", Value: req.SKU}
	}

	v := &model.Variant{
		ID:           uuid.New(),
		ProductID:    productID,
		TenantID:     tenantID,
		SKU:          strings.ToUpper(req.SKU),
		Size:         req.Size,
		Color:        req.Color,
		ColorHex:     req.ColorHex,
		Price:        req.Price,
		ComparePrice: req.ComparePrice,
		CostPrice:    req.CostPrice,
		WeightGrams:  req.WeightGrams,
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.repo.CreateVariant(ctx, v); err != nil {
		return nil, fmt.Errorf("ProductService.CreateVariant: %w", err)
	}

	s.logger.Info("variant_created",
		zap.String("sku", v.SKU),
		zap.String("product_id", productID.String()),
	)
	return v, nil
}

func (s *productService) ListVariants(ctx context.Context, productID, tenantID uuid.UUID) ([]*model.Variant, error) {
	// Verify product belongs to tenant
	p, err := s.repo.GetProductByID(ctx, productID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("ProductService.ListVariants: %w", err)
	}
	if p == nil {
		return nil, &domainerrors.NotFoundError{Resource: "product", ID: productID.String()}
	}
	return s.repo.ListVariants(ctx, productID)
}