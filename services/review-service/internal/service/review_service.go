package service

import (
	"context"
	"fmt"
	"time"

	"github.com/fashion-platform/review-service/internal/model"
	"github.com/fashion-platform/review-service/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ReviewService interface {
	CreateReview(ctx context.Context, tenantID, userID uuid.UUID, req *model.CreateReviewRequest) (*model.ReviewResponse, error)
	GetReview(ctx context.Context, tenantID, reviewID uuid.UUID) (*model.ReviewResponse, error)
	ListProductReviews(ctx context.Context, tenantID, productID uuid.UUID, status string, limit, offset int) ([]model.ReviewResponse, int64, error)
	ListUserReviews(ctx context.Context, tenantID, userID uuid.UUID, limit, offset int) ([]model.ReviewResponse, int64, error)
	UpdateReview(ctx context.Context, tenantID, userID, reviewID uuid.UUID, req *model.UpdateReviewRequest) (*model.ReviewResponse, error)
	DeleteReview(ctx context.Context, tenantID, userID, reviewID uuid.UUID) error
	ModerateReview(ctx context.Context, tenantID, reviewID uuid.UUID, req *model.ModerateReviewRequest) (*model.ReviewResponse, error)
	VoteReview(ctx context.Context, tenantID, userID, reviewID uuid.UUID, req *model.VoteRequest) error
	GetProductRating(ctx context.Context, tenantID, productID uuid.UUID) (*model.ProductRating, error)
}

type reviewService struct {
	repo repository.ReviewRepository
	log  *zap.Logger
}

func NewReviewService(repo repository.ReviewRepository, log *zap.Logger) ReviewService {
	return &reviewService{repo: repo, log: log}
}

func (s *reviewService) CreateReview(ctx context.Context, tenantID, userID uuid.UUID, req *model.CreateReviewRequest) (*model.ReviewResponse, error) {
	productID, _ := uuid.Parse(req.ProductID)

	// One review per user per product
	existing, err := s.repo.GetReviewByUserAndProduct(ctx, tenantID, userID, productID)
	if err != nil {
		return nil, fmt.Errorf("ReviewService.CreateReview: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("you have already reviewed this product")
	}

	review := &model.Review{
		ID:        uuid.New(),
		TenantID:  tenantID,
		ProductID: productID,
		UserID:    userID,
		Rating:    req.Rating,
		Title:     req.Title,
		Body:      req.Body,
		Status:    model.ReviewStatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if req.OrderID != "" {
		oid, _ := uuid.Parse(req.OrderID)
		review.OrderID = &oid
		review.IsVerified = true // verified purchase
	}

	var images []model.ReviewImage
	for i, url := range req.ImageURLs {
		images = append(images, model.ReviewImage{
			ID:        uuid.New(),
			ReviewID:  review.ID,
			URL:       url,
			SortOrder: i,
			CreatedAt: time.Now(),
		})
	}

	if err := s.repo.CreateReview(ctx, review, images); err != nil {
		return nil, fmt.Errorf("ReviewService.CreateReview: %w", err)
	}
	return s.buildResponse(ctx, review)
}

func (s *reviewService) GetReview(ctx context.Context, tenantID, reviewID uuid.UUID) (*model.ReviewResponse, error) {
	review, err := s.repo.GetReviewByID(ctx, reviewID)
	if err != nil {
		return nil, fmt.Errorf("ReviewService.GetReview: %w", err)
	}
	if review == nil || review.TenantID != tenantID {
		return nil, nil
	}
	return s.buildResponse(ctx, review)
}

func (s *reviewService) ListProductReviews(ctx context.Context, tenantID, productID uuid.UUID, status string, limit, offset int) ([]model.ReviewResponse, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	reviews, total, err := s.repo.ListProductReviews(ctx, tenantID, productID, status, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("ReviewService.ListProductReviews: %w", err)
	}
	var result []model.ReviewResponse
	for i := range reviews {
		resp, err := s.buildResponse(ctx, &reviews[i])
		if err != nil {
			continue
		}
		result = append(result, *resp)
	}
	if result == nil {
		result = []model.ReviewResponse{}
	}
	return result, total, nil
}

func (s *reviewService) ListUserReviews(ctx context.Context, tenantID, userID uuid.UUID, limit, offset int) ([]model.ReviewResponse, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	reviews, total, err := s.repo.ListUserReviews(ctx, tenantID, userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("ReviewService.ListUserReviews: %w", err)
	}
	var result []model.ReviewResponse
	for i := range reviews {
		resp, err := s.buildResponse(ctx, &reviews[i])
		if err != nil {
			continue
		}
		result = append(result, *resp)
	}
	if result == nil {
		result = []model.ReviewResponse{}
	}
	return result, total, nil
}

func (s *reviewService) UpdateReview(ctx context.Context, tenantID, userID, reviewID uuid.UUID, req *model.UpdateReviewRequest) (*model.ReviewResponse, error) {
	review, err := s.repo.GetReviewByID(ctx, reviewID)
	if err != nil {
		return nil, fmt.Errorf("ReviewService.UpdateReview: %w", err)
	}
	if review == nil || review.TenantID != tenantID {
		return nil, fmt.Errorf("review not found")
	}
	if review.UserID != userID {
		return nil, fmt.Errorf("you can only edit your own reviews")
	}

	updates := map[string]interface{}{"status": model.ReviewStatusPending} // re-moderate on edit
	if req.Rating > 0 {
		updates["rating"] = req.Rating
	}
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Body != "" {
		updates["body"] = req.Body
	}
	if err := s.repo.UpdateReview(ctx, reviewID, updates); err != nil {
		return nil, fmt.Errorf("ReviewService.UpdateReview: %w", err)
	}
	return s.GetReview(ctx, tenantID, reviewID)
}

func (s *reviewService) DeleteReview(ctx context.Context, tenantID, userID, reviewID uuid.UUID) error {
	review, err := s.repo.GetReviewByID(ctx, reviewID)
	if err != nil {
		return fmt.Errorf("ReviewService.DeleteReview: %w", err)
	}
	if review == nil || review.TenantID != tenantID {
		return fmt.Errorf("review not found")
	}
	if review.UserID != userID {
		return fmt.Errorf("you can only delete your own reviews")
	}
	return s.repo.DeleteReview(ctx, reviewID)
}

func (s *reviewService) ModerateReview(ctx context.Context, tenantID, reviewID uuid.UUID, req *model.ModerateReviewRequest) (*model.ReviewResponse, error) {
	review, err := s.repo.GetReviewByID(ctx, reviewID)
	if err != nil {
		return nil, fmt.Errorf("ReviewService.ModerateReview: %w", err)
	}
	if review == nil || review.TenantID != tenantID {
		return nil, fmt.Errorf("review not found")
	}
	if err := s.repo.UpdateReview(ctx, reviewID, map[string]interface{}{"status": req.Status}); err != nil {
		return nil, fmt.Errorf("ReviewService.ModerateReview: %w", err)
	}
	return s.GetReview(ctx, tenantID, reviewID)
}

func (s *reviewService) VoteReview(ctx context.Context, tenantID, userID, reviewID uuid.UUID, req *model.VoteRequest) error {
	review, err := s.repo.GetReviewByID(ctx, reviewID)
	if err != nil {
		return fmt.Errorf("ReviewService.VoteReview: %w", err)
	}
	if review == nil || review.TenantID != tenantID {
		return fmt.Errorf("review not found")
	}
	if review.UserID == userID {
		return fmt.Errorf("you cannot vote on your own review")
	}
	vote := &model.ReviewVote{
		ID:        uuid.New(),
		ReviewID:  reviewID,
		UserID:    userID,
		Helpful:   req.Helpful,
		CreatedAt: time.Now(),
	}
	return s.repo.UpsertVote(ctx, vote)
}

func (s *reviewService) GetProductRating(ctx context.Context, tenantID, productID uuid.UUID) (*model.ProductRating, error) {
	return s.repo.GetProductRatingStats(ctx, tenantID, productID)
}

func (s *reviewService) buildResponse(ctx context.Context, review *model.Review) (*model.ReviewResponse, error) {
	images, _ := s.repo.GetImages(ctx, review.ID)
	if images == nil {
		images = []model.ReviewImage{}
	}
	return &model.ReviewResponse{
		ID:           review.ID,
		TenantID:     review.TenantID,
		ProductID:    review.ProductID,
		UserID:       review.UserID,
		OrderID:      review.OrderID,
		Rating:       review.Rating,
		Title:        review.Title,
		Body:         review.Body,
		Status:       review.Status,
		IsVerified:   review.IsVerified,
		HelpfulCount: review.HelpfulCount,
		Images:       images,
		CreatedAt:    review.CreatedAt,
		UpdatedAt:    review.UpdatedAt,
	}, nil
}
