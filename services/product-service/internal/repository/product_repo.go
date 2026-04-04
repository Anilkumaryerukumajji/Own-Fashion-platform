package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fashion-platform/product-service/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ProductRepository interface {
	// Categories
	CreateCategory(ctx context.Context, c *model.Category) error
	ListCategories(ctx context.Context, tenantID uuid.UUID) ([]*model.Category, error)
	GetCategoryByID(ctx context.Context, id, tenantID uuid.UUID) (*model.Category, error)

	// Products
	CreateProduct(ctx context.Context, p *model.Product) error
	GetProductByID(ctx context.Context, id, tenantID uuid.UUID) (*model.Product, error)
	GetProductBySlug(ctx context.Context, slug string, tenantID uuid.UUID) (*model.Product, error)
	ListProducts(ctx context.Context, tenantID uuid.UUID, page, limit int, status string) ([]*model.Product, int64, error)
	UpdateProduct(ctx context.Context, p *model.Product) error
	DeleteProduct(ctx context.Context, id, tenantID uuid.UUID) error

	// Variants
	CreateVariant(ctx context.Context, v *model.Variant) error
	ListVariants(ctx context.Context, productID uuid.UUID) ([]*model.Variant, error)
	GetVariantBySKU(ctx context.Context, sku string, tenantID uuid.UUID) (*model.Variant, error)
}

type productRepo struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepo{db: db}
}

// ── Categories ────────────────────────────────────────────────────────────────

func (r *productRepo) CreateCategory(ctx context.Context, c *model.Category) error {
	if err := r.db.WithContext(ctx).Table("shared.categories").Create(c).Error; err != nil {
		return fmt.Errorf("ProductRepo.CreateCategory: %w", err)
	}
	return nil
}

func (r *productRepo) ListCategories(ctx context.Context, tenantID uuid.UUID) ([]*model.Category, error) {
	var cats []*model.Category
	if err := r.db.WithContext(ctx).Table("shared.categories").
		Where("tenant_id = ? AND is_active = true", tenantID).
		Order("sort_order ASC, name ASC").
		Find(&cats).Error; err != nil {
		return nil, fmt.Errorf("ProductRepo.ListCategories: %w", err)
	}
	return cats, nil
}

func (r *productRepo) GetCategoryByID(ctx context.Context, id, tenantID uuid.UUID) (*model.Category, error) {
	var c model.Category
	err := r.db.WithContext(ctx).Table("shared.categories").
		Where("id = ? AND tenant_id = ?", id, tenantID).
		First(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ProductRepo.GetCategoryByID: %w", err)
	}
	return &c, nil
}

// ── Products ──────────────────────────────────────────────────────────────────

func (r *productRepo) CreateProduct(ctx context.Context, p *model.Product) error {
	if err := r.db.WithContext(ctx).Table("shared.products").Create(p).Error; err != nil {
		return fmt.Errorf("ProductRepo.CreateProduct: %w", err)
	}
	return nil
}

func (r *productRepo) GetProductByID(ctx context.Context, id, tenantID uuid.UUID) (*model.Product, error) {
	var p model.Product
	err := r.db.WithContext(ctx).Table("shared.products").
		Where("id = ? AND tenant_id = ? AND deleted_at IS NULL", id, tenantID).
		First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ProductRepo.GetProductByID: %w", err)
	}
	return &p, nil
}

func (r *productRepo) GetProductBySlug(ctx context.Context, slug string, tenantID uuid.UUID) (*model.Product, error) {
	var p model.Product
	err := r.db.WithContext(ctx).Table("shared.products").
		Where("slug = ? AND tenant_id = ? AND deleted_at IS NULL", slug, tenantID).
		First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ProductRepo.GetProductBySlug: %w", err)
	}
	return &p, nil
}

func (r *productRepo) ListProducts(ctx context.Context, tenantID uuid.UUID, page, limit int, status string) ([]*model.Product, int64, error) {
	var products []*model.Product
	var total int64
	offset := (page - 1) * limit

	q := r.db.WithContext(ctx).Table("shared.products").
		Where("tenant_id = ? AND deleted_at IS NULL", tenantID)
	if status != "" {
		q = q.Where("status = ?", status)
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("ProductRepo.ListProducts count: %w", err)
	}
	if err := q.Order("created_at DESC").Offset(offset).Limit(limit).Find(&products).Error; err != nil {
		return nil, 0, fmt.Errorf("ProductRepo.ListProducts: %w", err)
	}
	return products, total, nil
}

func (r *productRepo) UpdateProduct(ctx context.Context, p *model.Product) error {
	if err := r.db.WithContext(ctx).Table("shared.products").
		Where("id = ? AND tenant_id = ?", p.ID, p.TenantID).
		Updates(p).Error; err != nil {
		return fmt.Errorf("ProductRepo.UpdateProduct: %w", err)
	}
	return nil
}

func (r *productRepo) DeleteProduct(ctx context.Context, id, tenantID uuid.UUID) error {
	return r.db.WithContext(ctx).Table("shared.products").
		Where("id = ? AND tenant_id = ?", id, tenantID).
		Update("deleted_at", time.Now()).Error
}

// ── Variants ──────────────────────────────────────────────────────────────────

func (r *productRepo) CreateVariant(ctx context.Context, v *model.Variant) error {
	if err := r.db.WithContext(ctx).Table("shared.product_variants").Create(v).Error; err != nil {
		return fmt.Errorf("ProductRepo.CreateVariant: %w", err)
	}
	return nil
}

func (r *productRepo) ListVariants(ctx context.Context, productID uuid.UUID) ([]*model.Variant, error) {
	var variants []*model.Variant
	if err := r.db.WithContext(ctx).Table("shared.product_variants").
		Where("product_id = ? AND is_active = true", productID).
		Order("size ASC, color ASC").
		Find(&variants).Error; err != nil {
		return nil, fmt.Errorf("ProductRepo.ListVariants: %w", err)
	}
	return variants, nil
}

func (r *productRepo) GetVariantBySKU(ctx context.Context, sku string, tenantID uuid.UUID) (*model.Variant, error) {
	var v model.Variant
	err := r.db.WithContext(ctx).Table("shared.product_variants").
		Where("sku = ? AND tenant_id = ?", sku, tenantID).
		First(&v).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ProductRepo.GetVariantBySKU: %w", err)
	}
	return &v, nil
}