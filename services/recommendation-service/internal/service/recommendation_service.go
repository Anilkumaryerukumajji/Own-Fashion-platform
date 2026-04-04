package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/fashion-platform/recommendation-service/internal/model"
	"github.com/fashion-platform/recommendation-service/internal/repository"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/zap"
)

const cacheTTL = 10 * time.Minute

type RecommendationService interface {
	TrackEvent(ctx context.Context, tenantID, userID uuid.UUID, req *model.TrackEventRequest) error
	GetPersonalized(ctx context.Context, tenantID, userID uuid.UUID, limit int) (*model.RecommendationResponse, error)
	GetSimilar(ctx context.Context, tenantID uuid.UUID, productID, category, brand string, limit int) (*model.RecommendationResponse, error)
	GetTrending(ctx context.Context, tenantID uuid.UUID, limit int) (*model.RecommendationResponse, error)
	GetUserHistory(ctx context.Context, tenantID, userID uuid.UUID, limit int) ([]model.UserEvent, error)
}

type recommendationService struct {
	repo  repository.RecommendationRepository
	redis *redis.Client
	log   *zap.Logger
}

func NewRecommendationService(repo repository.RecommendationRepository, rdb *redis.Client, log *zap.Logger) RecommendationService {
	return &recommendationService{repo: repo, redis: rdb, log: log}
}

func (s *recommendationService) TrackEvent(ctx context.Context, tenantID, userID uuid.UUID, req *model.TrackEventRequest) error {
	score := model.EventScores[req.EventType]
	event := &model.UserEvent{
		ID:        bson.NewObjectID(),
		TenantID:  tenantID.String(),
		UserID:    userID.String(),
		ProductID: req.ProductID,
		EventType: req.EventType,
		Category:  req.Category,
		Brand:     req.Brand,
		Score:     score,
		CreatedAt: time.Now(),
	}
	if err := s.repo.TrackEvent(ctx, event); err != nil {
		return fmt.Errorf("RecommendationService.TrackEvent: %w", err)
	}

	// Update affinity score
	affinities, _ := s.repo.GetUserAffinities(ctx, tenantID.String(), userID.String(), 100)
	currentScore := 0.0
	for _, a := range affinities {
		if a.ProductID == req.ProductID {
			currentScore = a.Score
			break
		}
	}
	aff := &model.ProductAffinity{
		ID:        bson.NewObjectID(),
		TenantID:  tenantID.String(),
		UserID:    userID.String(),
		ProductID: req.ProductID,
		Score:     currentScore + score,
		UpdatedAt: time.Now(),
	}
	s.repo.UpsertAffinity(ctx, aff)

	// Invalidate cache
	s.invalidateCache(ctx, tenantID.String(), userID.String())
	return nil
}

func (s *recommendationService) GetPersonalized(ctx context.Context, tenantID, userID uuid.UUID, limit int) (*model.RecommendationResponse, error) {
	if limit <= 0 {
		limit = 10
	}
	cacheKey := fmt.Sprintf("rec:personal:%s:%s:%d", tenantID, userID, limit)

	// Try cache first
	if cached, err := s.redis.Get(ctx, cacheKey).Result(); err == nil {
		var resp model.RecommendationResponse
		if json.Unmarshal([]byte(cached), &resp) == nil {
			return &resp, nil
		}
	}

	affinities, err := s.repo.GetUserAffinities(ctx, tenantID.String(), userID.String(), limit)
	if err != nil {
		return nil, fmt.Errorf("RecommendationService.GetPersonalized: %w", err)
	}

	strategy := "personalized"
	recs := make([]model.Recommendation, 0, len(affinities))

	if len(affinities) > 0 {
		for _, a := range affinities {
			recs = append(recs, model.Recommendation{
				ProductID: a.ProductID,
				Score:     a.Score,
				Reason:    "based_on_behavior",
			})
		}
	} else {
		// Fallback to trending
		strategy = "trending_fallback"
		recs, err = s.repo.GetTrendingProducts(ctx, tenantID.String(), time.Now().Add(-7*24*time.Hour), limit)
		if err != nil {
			recs = []model.Recommendation{}
		}
	}

	resp := &model.RecommendationResponse{
		UserID:          userID.String(),
		TenantID:        tenantID,
		Recommendations: recs,
		Strategy:        strategy,
	}

	// Cache result
	if data, err := json.Marshal(resp); err == nil {
		s.redis.Set(ctx, cacheKey, data, cacheTTL)
	}
	return resp, nil
}

func (s *recommendationService) GetSimilar(ctx context.Context, tenantID uuid.UUID, productID, category, brand string, limit int) (*model.RecommendationResponse, error) {
	if limit <= 0 {
		limit = 10
	}
	cacheKey := fmt.Sprintf("rec:similar:%s:%s:%d", tenantID, productID, limit)
	if cached, err := s.redis.Get(ctx, cacheKey).Result(); err == nil {
		var resp model.RecommendationResponse
		if json.Unmarshal([]byte(cached), &resp) == nil {
			return &resp, nil
		}
	}

	seen := map[string]bool{productID: true}
	recs := make([]model.Recommendation, 0, limit)

	// By category first
	if category != "" {
		catRecs, _ := s.repo.GetSimilarByCategory(ctx, tenantID.String(), category, productID, limit)
		for _, r := range catRecs {
			if !seen[r.ProductID] {
				recs = append(recs, r)
				seen[r.ProductID] = true
			}
		}
	}

	// Fill with brand if needed
	if brand != "" && len(recs) < limit {
		brandRecs, _ := s.repo.GetSimilarByBrand(ctx, tenantID.String(), brand, productID, limit)
		for _, r := range brandRecs {
			if !seen[r.ProductID] && len(recs) < limit {
				recs = append(recs, r)
				seen[r.ProductID] = true
			}
		}
	}

	resp := &model.RecommendationResponse{
		TenantID:        tenantID,
		Recommendations: recs,
		Strategy:        "similar_items",
	}
	if data, err := json.Marshal(resp); err == nil {
		s.redis.Set(ctx, cacheKey, data, cacheTTL)
	}
	return resp, nil
}

func (s *recommendationService) GetTrending(ctx context.Context, tenantID uuid.UUID, limit int) (*model.RecommendationResponse, error) {
	if limit <= 0 {
		limit = 10
	}
	cacheKey := fmt.Sprintf("rec:trending:%s:%d", tenantID, limit)
	if cached, err := s.redis.Get(ctx, cacheKey).Result(); err == nil {
		var resp model.RecommendationResponse
		if json.Unmarshal([]byte(cached), &resp) == nil {
			return &resp, nil
		}
	}

	since := time.Now().Add(-7 * 24 * time.Hour)
	recs, err := s.repo.GetTrendingProducts(ctx, tenantID.String(), since, limit)
	if err != nil {
		return nil, fmt.Errorf("RecommendationService.GetTrending: %w", err)
	}
	if recs == nil {
		recs = []model.Recommendation{}
	}

	resp := &model.RecommendationResponse{
		TenantID:        tenantID,
		Recommendations: recs,
		Strategy:        "trending",
	}
	if data, err := json.Marshal(resp); err == nil {
		s.redis.Set(ctx, cacheKey, data, cacheTTL)
	}
	return resp, nil
}

func (s *recommendationService) GetUserHistory(ctx context.Context, tenantID, userID uuid.UUID, limit int) ([]model.UserEvent, error) {
	if limit <= 0 {
		limit = 20
	}
	events, err := s.repo.GetUserEvents(ctx, tenantID.String(), userID.String(), limit)
	if err != nil {
		return nil, fmt.Errorf("RecommendationService.GetUserHistory: %w", err)
	}
	if events == nil {
		events = []model.UserEvent{}
	}
	return events, nil
}

func (s *recommendationService) invalidateCache(ctx context.Context, tenantID, userID string) {
	keys := []string{
		fmt.Sprintf("rec:personal:%s:%s:*", tenantID, userID),
		fmt.Sprintf("rec:trending:%s:*", tenantID),
	}
	for _, pattern := range keys {
		if iter := s.redis.Scan(ctx, 0, pattern, 100).Iterator(); iter != nil {
			for iter.Next(ctx) {
				s.redis.Del(ctx, iter.Val())
			}
		}
	}
}
