package service

import (
	"context"
	"fmt"
	"time"

	"github.com/fashion-platform/size-service/internal/model"
	"github.com/fashion-platform/size-service/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SizeService interface {
	CreateSizeChart(ctx context.Context, tenantID uuid.UUID, req *model.CreateSizeChartRequest) (*model.SizeChartResponse, error)
	GetSizeChart(ctx context.Context, tenantID, chartID uuid.UUID) (*model.SizeChartResponse, error)
	ListSizeCharts(ctx context.Context, tenantID uuid.UUID, categoryType string) ([]model.SizeChartResponse, error)
	DeleteSizeChart(ctx context.Context, tenantID, chartID uuid.UUID) error
	AddSizeEntry(ctx context.Context, tenantID, chartID uuid.UUID, req *model.AddSizeEntryRequest) (*model.SizeChartResponse, error)
	DeleteSizeEntry(ctx context.Context, tenantID, chartID, entryID uuid.UUID) error
	AssignChartToProduct(ctx context.Context, tenantID uuid.UUID, req *model.AssignChartRequest) error
	GetProductSizeChart(ctx context.Context, tenantID, productID uuid.UUID) (*model.SizeChartResponse, error)
	RecommendSize(ctx context.Context, tenantID, productID uuid.UUID, measurements *model.MeasurementInput) (*model.SizeRecommendationResponse, error)
}

type sizeService struct {
	repo repository.SizeRepository
	log  *zap.Logger
}

func NewSizeService(repo repository.SizeRepository, log *zap.Logger) SizeService {
	return &sizeService{repo: repo, log: log}
}

func (s *sizeService) CreateSizeChart(ctx context.Context, tenantID uuid.UUID, req *model.CreateSizeChartRequest) (*model.SizeChartResponse, error) {
	chart := &model.SizeChart{
		ID:           uuid.New(),
		TenantID:     tenantID,
		Name:         req.Name,
		CategoryType: req.CategoryType,
		SizeSystem:   req.SizeSystem,
		Description:  req.Description,
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := s.repo.CreateSizeChart(ctx, chart); err != nil {
		return nil, fmt.Errorf("SizeService.CreateSizeChart: %w", err)
	}
	return s.buildChartResponse(ctx, chart)
}

func (s *sizeService) GetSizeChart(ctx context.Context, tenantID, chartID uuid.UUID) (*model.SizeChartResponse, error) {
	chart, err := s.repo.GetSizeChartByID(ctx, chartID)
	if err != nil {
		return nil, fmt.Errorf("SizeService.GetSizeChart: %w", err)
	}
	if chart == nil || chart.TenantID != tenantID {
		return nil, nil
	}
	return s.buildChartResponse(ctx, chart)
}

func (s *sizeService) ListSizeCharts(ctx context.Context, tenantID uuid.UUID, categoryType string) ([]model.SizeChartResponse, error) {
	charts, err := s.repo.ListSizeCharts(ctx, tenantID, categoryType)
	if err != nil {
		return nil, fmt.Errorf("SizeService.ListSizeCharts: %w", err)
	}
	var result []model.SizeChartResponse
	for i := range charts {
		resp, err := s.buildChartResponse(ctx, &charts[i])
		if err != nil {
			continue
		}
		result = append(result, *resp)
	}
	if result == nil {
		result = []model.SizeChartResponse{}
	}
	return result, nil
}

func (s *sizeService) DeleteSizeChart(ctx context.Context, tenantID, chartID uuid.UUID) error {
	chart, err := s.repo.GetSizeChartByID(ctx, chartID)
	if err != nil {
		return fmt.Errorf("SizeService.DeleteSizeChart: %w", err)
	}
	if chart == nil || chart.TenantID != tenantID {
		return fmt.Errorf("size chart not found")
	}
	return s.repo.DeleteSizeChart(ctx, chartID)
}

func (s *sizeService) AddSizeEntry(ctx context.Context, tenantID, chartID uuid.UUID, req *model.AddSizeEntryRequest) (*model.SizeChartResponse, error) {
	chart, err := s.repo.GetSizeChartByID(ctx, chartID)
	if err != nil {
		return nil, fmt.Errorf("SizeService.AddSizeEntry: %w", err)
	}
	if chart == nil || chart.TenantID != tenantID {
		return nil, fmt.Errorf("size chart not found")
	}
	entry := &model.SizeEntry{
		ID:          uuid.New(),
		SizeChartID: chartID,
		TenantID:    tenantID,
		Label:       req.Label,
		SortOrder:   req.SortOrder,
		ChestMin:    req.ChestMin,
		ChestMax:    req.ChestMax,
		WaistMin:    req.WaistMin,
		WaistMax:    req.WaistMax,
		HipMin:      req.HipMin,
		HipMax:      req.HipMax,
		LengthMin:   req.LengthMin,
		LengthMax:   req.LengthMax,
		ShoulderMin: req.ShoulderMin,
		ShoulderMax: req.ShoulderMax,
		CreatedAt:   time.Now(),
	}
	if err := s.repo.AddSizeEntry(ctx, entry); err != nil {
		return nil, fmt.Errorf("SizeService.AddSizeEntry: %w", err)
	}
	return s.buildChartResponse(ctx, chart)
}

func (s *sizeService) DeleteSizeEntry(ctx context.Context, tenantID, chartID, entryID uuid.UUID) error {
	chart, err := s.repo.GetSizeChartByID(ctx, chartID)
	if err != nil {
		return fmt.Errorf("SizeService.DeleteSizeEntry: %w", err)
	}
	if chart == nil || chart.TenantID != tenantID {
		return fmt.Errorf("size chart not found")
	}
	return s.repo.DeleteSizeEntry(ctx, entryID)
}

func (s *sizeService) AssignChartToProduct(ctx context.Context, tenantID uuid.UUID, req *model.AssignChartRequest) error {
	productID, _ := uuid.Parse(req.ProductID)
	chartID, _ := uuid.Parse(req.SizeChartID)
	chart, err := s.repo.GetSizeChartByID(ctx, chartID)
	if err != nil {
		return fmt.Errorf("SizeService.AssignChartToProduct: %w", err)
	}
	if chart == nil || chart.TenantID != tenantID {
		return fmt.Errorf("size chart not found")
	}
	rec := &model.SizeRecommendation{
		ID:          uuid.New(),
		TenantID:    tenantID,
		ProductID:   productID,
		SizeChartID: chartID,
		FitType:     req.FitType,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	return s.repo.AssignChartToProduct(ctx, rec)
}

func (s *sizeService) GetProductSizeChart(ctx context.Context, tenantID, productID uuid.UUID) (*model.SizeChartResponse, error) {
	chart, err := s.repo.GetChartByProductID(ctx, tenantID, productID)
	if err != nil {
		return nil, fmt.Errorf("SizeService.GetProductSizeChart: %w", err)
	}
	if chart == nil {
		return nil, nil
	}
	return s.buildChartResponse(ctx, chart)
}

func (s *sizeService) RecommendSize(ctx context.Context, tenantID, productID uuid.UUID, m *model.MeasurementInput) (*model.SizeRecommendationResponse, error) {
	rec, err := s.repo.GetProductChart(ctx, tenantID, productID)
	if err != nil {
		return nil, fmt.Errorf("SizeService.RecommendSize: %w", err)
	}
	if rec == nil {
		return nil, fmt.Errorf("no size chart assigned to this product")
	}
	chart, err := s.repo.GetSizeChartByID(ctx, rec.SizeChartID)
	if err != nil || chart == nil {
		return nil, fmt.Errorf("size chart not found")
	}
	entries, err := s.repo.GetSizeEntries(ctx, chart.ID)
	if err != nil {
		return nil, fmt.Errorf("SizeService.RecommendSize entries: %w", err)
	}
	recommended, alsoFits := recommendFromMeasurements(entries, m)
	chartResp, _ := s.buildChartResponse(ctx, chart)
	return &model.SizeRecommendationResponse{
		ProductID:   productID,
		SizeChartID: chart.ID,
		FitType:     rec.FitType,
		Recommended: recommended,
		AlsoFits:    alsoFits,
		SizeChart:   chartResp,
	}, nil
}

func (s *sizeService) buildChartResponse(ctx context.Context, chart *model.SizeChart) (*model.SizeChartResponse, error) {
	entries, _ := s.repo.GetSizeEntries(ctx, chart.ID)
	if entries == nil {
		entries = []model.SizeEntry{}
	}
	return &model.SizeChartResponse{
		ID:           chart.ID,
		TenantID:     chart.TenantID,
		Name:         chart.Name,
		CategoryType: chart.CategoryType,
		SizeSystem:   chart.SizeSystem,
		Description:  chart.Description,
		IsActive:     chart.IsActive,
		Entries:      entries,
		CreatedAt:    chart.CreatedAt,
		UpdatedAt:    chart.UpdatedAt,
	}, nil
}

func recommendFromMeasurements(entries []model.SizeEntry, m *model.MeasurementInput) (string, []string) {
	if len(entries) == 0 {
		return "", nil
	}
	type scored struct {
		label string
		score int
	}
	var scores []scored
	for _, e := range entries {
		s := 0
		if m.Chest > 0 && e.ChestMax > 0 {
			if m.Chest >= e.ChestMin && m.Chest <= e.ChestMax {
				s += 3
			}
		}
		if m.Waist > 0 && e.WaistMax > 0 {
			if m.Waist >= e.WaistMin && m.Waist <= e.WaistMax {
				s += 3
			}
		}
		if m.Hip > 0 && e.HipMax > 0 {
			if m.Hip >= e.HipMin && m.Hip <= e.HipMax {
				s += 2
			}
		}
		scores = append(scores, scored{label: e.Label, score: s})
	}
	for i := 0; i < len(scores)-1; i++ {
		for j := i + 1; j < len(scores); j++ {
			if scores[j].score > scores[i].score {
				scores[i], scores[j] = scores[j], scores[i]
			}
		}
	}
	if len(scores) == 0 || scores[0].score == 0 {
		mid := entries[len(entries)/2]
		return mid.Label, nil
	}
	recommended := scores[0].label
	var alsoFits []string
	for _, sc := range scores[1:] {
		if sc.score > 0 {
			alsoFits = append(alsoFits, sc.label)
		}
	}
	if alsoFits == nil { alsoFits = []string{} }
	return recommended, alsoFits
}
