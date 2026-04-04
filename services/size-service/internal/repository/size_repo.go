package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fashion-platform/size-service/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SizeRepository interface {
	CreateSizeChart(ctx context.Context, chart *model.SizeChart) error
	GetSizeChartByID(ctx context.Context, chartID uuid.UUID) (*model.SizeChart, error)
	ListSizeCharts(ctx context.Context, tenantID uuid.UUID, categoryType string) ([]model.SizeChart, error)
	UpdateSizeChart(ctx context.Context, chartID uuid.UUID, updates map[string]interface{}) error
	DeleteSizeChart(ctx context.Context, chartID uuid.UUID) error
	AddSizeEntry(ctx context.Context, entry *model.SizeEntry) error
	GetSizeEntries(ctx context.Context, chartID uuid.UUID) ([]model.SizeEntry, error)
	DeleteSizeEntry(ctx context.Context, entryID uuid.UUID) error
	AssignChartToProduct(ctx context.Context, rec *model.SizeRecommendation) error
	GetProductChart(ctx context.Context, tenantID, productID uuid.UUID) (*model.SizeRecommendation, error)
	GetChartByProductID(ctx context.Context, tenantID, productID uuid.UUID) (*model.SizeChart, error)
}

type sizeRepo struct {
	db *gorm.DB
}

func NewSizeRepository(db *gorm.DB) SizeRepository {
	return &sizeRepo{db: db}
}

func (r *sizeRepo) CreateSizeChart(ctx context.Context, chart *model.SizeChart) error {
	if err := r.db.WithContext(ctx).Table("shared.size_charts").Create(chart).Error; err != nil {
		return fmt.Errorf("SizeRepo.CreateSizeChart: %w", err)
	}
	return nil
}

func (r *sizeRepo) GetSizeChartByID(ctx context.Context, chartID uuid.UUID) (*model.SizeChart, error) {
	var chart model.SizeChart
	err := r.db.WithContext(ctx).Table("shared.size_charts").
		Where("id = ?", chartID).First(&chart).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("SizeRepo.GetSizeChartByID: %w", err)
	}
	return &chart, nil
}

func (r *sizeRepo) ListSizeCharts(ctx context.Context, tenantID uuid.UUID, categoryType string) ([]model.SizeChart, error) {
	query := r.db.WithContext(ctx).Table("shared.size_charts").
		Where("tenant_id = ? AND is_active = true", tenantID)
	if categoryType != "" {
		query = query.Where("category_type = ?", categoryType)
	}
	var charts []model.SizeChart
	if err := query.Order("created_at DESC").Find(&charts).Error; err != nil {
		return nil, fmt.Errorf("SizeRepo.ListSizeCharts: %w", err)
	}
	return charts, nil
}

func (r *sizeRepo) UpdateSizeChart(ctx context.Context, chartID uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now()
	return r.db.WithContext(ctx).Table("shared.size_charts").
		Where("id = ?", chartID).Updates(updates).Error
}

func (r *sizeRepo) DeleteSizeChart(ctx context.Context, chartID uuid.UUID) error {
	return r.db.WithContext(ctx).Table("shared.size_charts").
		Where("id = ?", chartID).Update("is_active", false).Error
}

func (r *sizeRepo) AddSizeEntry(ctx context.Context, entry *model.SizeEntry) error {
	if err := r.db.WithContext(ctx).Table("shared.size_entries").Create(entry).Error; err != nil {
		return fmt.Errorf("SizeRepo.AddSizeEntry: %w", err)
	}
	return nil
}

func (r *sizeRepo) GetSizeEntries(ctx context.Context, chartID uuid.UUID) ([]model.SizeEntry, error) {
	var entries []model.SizeEntry
	if err := r.db.WithContext(ctx).Table("shared.size_entries").
		Where("size_chart_id = ?", chartID).
		Order("sort_order ASC, created_at ASC").
		Find(&entries).Error; err != nil {
		return nil, fmt.Errorf("SizeRepo.GetSizeEntries: %w", err)
	}
	return entries, nil
}

func (r *sizeRepo) DeleteSizeEntry(ctx context.Context, entryID uuid.UUID) error {
	return r.db.WithContext(ctx).Table("shared.size_entries").
		Where("id = ?", entryID).Delete(nil).Error
}

func (r *sizeRepo) AssignChartToProduct(ctx context.Context, rec *model.SizeRecommendation) error {
	return r.db.WithContext(ctx).Table("shared.size_recommendations").
		Where("tenant_id = ? AND product_id = ?", rec.TenantID, rec.ProductID).
		Assign(map[string]interface{}{
			"size_chart_id": rec.SizeChartID,
			"fit_type":      rec.FitType,
			"updated_at":    time.Now(),
		}).
		FirstOrCreate(rec).Error
}

func (r *sizeRepo) GetProductChart(ctx context.Context, tenantID, productID uuid.UUID) (*model.SizeRecommendation, error) {
	var rec model.SizeRecommendation
	err := r.db.WithContext(ctx).Table("shared.size_recommendations").
		Where("tenant_id = ? AND product_id = ?", tenantID, productID).
		First(&rec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("SizeRepo.GetProductChart: %w", err)
	}
	return &rec, nil
}

func (r *sizeRepo) GetChartByProductID(ctx context.Context, tenantID, productID uuid.UUID) (*model.SizeChart, error) {
	// Get the recommendation first, then fetch the chart
	var rec model.SizeRecommendation
	err := r.db.WithContext(ctx).Table("shared.size_recommendations").
		Where("tenant_id = ? AND product_id = ?", tenantID, productID).
		First(&rec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("SizeRepo.GetChartByProductID rec: %w", err)
	}
	return r.GetSizeChartByID(ctx, rec.SizeChartID)
}
