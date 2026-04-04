package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fashion-platform/review-service/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ReviewRepository interface {
	CreateReview(ctx context.Context, review *model.Review, images []model.ReviewImage) error
	GetReviewByID(ctx context.Context, reviewID uuid.UUID) (*model.Review, error)
	GetReviewByUserAndProduct(ctx context.Context, tenantID, userID, productID uuid.UUID) (*model.Review, error)
	ListProductReviews(ctx context.Context, tenantID, productID uuid.UUID, status string, limit, offset int) ([]model.Review, int64, error)
	ListUserReviews(ctx context.Context, tenantID, userID uuid.UUID, limit, offset int) ([]model.Review, int64, error)
	UpdateReview(ctx context.Context, reviewID uuid.UUID, updates map[string]interface{}) error
	DeleteReview(ctx context.Context, reviewID uuid.UUID) error
	GetImages(ctx context.Context, reviewID uuid.UUID) ([]model.ReviewImage, error)
	AddImages(ctx context.Context, images []model.ReviewImage) error
	UpsertVote(ctx context.Context, vote *model.ReviewVote) error
	GetProductRatingStats(ctx context.Context, tenantID, productID uuid.UUID) (*model.ProductRating, error)
}

type reviewRepo struct {
	db *gorm.DB
}

func NewReviewRepository(db *gorm.DB) ReviewRepository {
	return &reviewRepo{db: db}
}

func (r *reviewRepo) CreateReview(ctx context.Context, review *model.Review, images []model.ReviewImage) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("shared.reviews").Create(review).Error; err != nil {
			return fmt.Errorf("ReviewRepo.CreateReview: %w", err)
		}
		if len(images) > 0 {
			if err := tx.Table("shared.review_images").Create(&images).Error; err != nil {
				return fmt.Errorf("ReviewRepo.CreateReview images: %w", err)
			}
		}
		return nil
	})
}

func (r *reviewRepo) GetReviewByID(ctx context.Context, reviewID uuid.UUID) (*model.Review, error) {
	var review model.Review
	err := r.db.WithContext(ctx).Table("shared.reviews").
		Where("id = ?", reviewID).First(&review).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ReviewRepo.GetReviewByID: %w", err)
	}
	return &review, nil
}

func (r *reviewRepo) GetReviewByUserAndProduct(ctx context.Context, tenantID, userID, productID uuid.UUID) (*model.Review, error) {
	var review model.Review
	err := r.db.WithContext(ctx).Table("shared.reviews").
		Where("tenant_id = ? AND user_id = ? AND product_id = ?", tenantID, userID, productID).
		First(&review).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ReviewRepo.GetReviewByUserAndProduct: %w", err)
	}
	return &review, nil
}

func (r *reviewRepo) ListProductReviews(ctx context.Context, tenantID, productID uuid.UUID, status string, limit, offset int) ([]model.Review, int64, error) {
	query := r.db.WithContext(ctx).Table("shared.reviews").
		Where("tenant_id = ? AND product_id = ?", tenantID, productID)
	if status != "" {
		query = query.Where("status = ?", status)
	} else {
		query = query.Where("status = ?", model.ReviewStatusApproved)
	}
	var total int64
	query.Count(&total)
	var reviews []model.Review
	if err := query.Order("helpful_count DESC, created_at DESC").Limit(limit).Offset(offset).Find(&reviews).Error; err != nil {
		return nil, 0, fmt.Errorf("ReviewRepo.ListProductReviews: %w", err)
	}
	return reviews, total, nil
}

func (r *reviewRepo) ListUserReviews(ctx context.Context, tenantID, userID uuid.UUID, limit, offset int) ([]model.Review, int64, error) {
	query := r.db.WithContext(ctx).Table("shared.reviews").
		Where("tenant_id = ? AND user_id = ?", tenantID, userID)
	var total int64
	query.Count(&total)
	var reviews []model.Review
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&reviews).Error; err != nil {
		return nil, 0, fmt.Errorf("ReviewRepo.ListUserReviews: %w", err)
	}
	return reviews, total, nil
}

func (r *reviewRepo) UpdateReview(ctx context.Context, reviewID uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now()
	return r.db.WithContext(ctx).Table("shared.reviews").
		Where("id = ?", reviewID).Updates(updates).Error
}

func (r *reviewRepo) DeleteReview(ctx context.Context, reviewID uuid.UUID) error {
	return r.db.WithContext(ctx).Table("shared.reviews").
		Where("id = ?", reviewID).Delete(nil).Error
}

func (r *reviewRepo) GetImages(ctx context.Context, reviewID uuid.UUID) ([]model.ReviewImage, error) {
	var images []model.ReviewImage
	if err := r.db.WithContext(ctx).Table("shared.review_images").
		Where("review_id = ?", reviewID).
		Order("sort_order ASC").Find(&images).Error; err != nil {
		return nil, fmt.Errorf("ReviewRepo.GetImages: %w", err)
	}
	return images, nil
}

func (r *reviewRepo) AddImages(ctx context.Context, images []model.ReviewImage) error {
	return r.db.WithContext(ctx).Table("shared.review_images").Create(&images).Error
}

func (r *reviewRepo) UpsertVote(ctx context.Context, vote *model.ReviewVote) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing model.ReviewVote
		err := tx.Table("shared.review_votes").
			Where("review_id = ? AND user_id = ?", vote.ReviewID, vote.UserID).
			First(&existing).Error

		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := tx.Table("shared.review_votes").Create(vote).Error; err != nil {
				return err
			}
			if vote.Helpful {
				return tx.Table("shared.reviews").Where("id = ?", vote.ReviewID).
					UpdateColumn("helpful_count", gorm.Expr("helpful_count + 1")).Error
			}
			return nil
		}
		if err != nil {
			return err
		}
		// Update existing vote
		delta := 0
		if vote.Helpful && !existing.Helpful {
			delta = 1
		} else if !vote.Helpful && existing.Helpful {
			delta = -1
		}
		if err := tx.Table("shared.review_votes").Where("id = ?", existing.ID).
			Update("helpful", vote.Helpful).Error; err != nil {
			return err
		}
		if delta != 0 {
			return tx.Table("shared.reviews").Where("id = ?", vote.ReviewID).
				UpdateColumn("helpful_count", gorm.Expr("helpful_count + ?", delta)).Error
		}
		return nil
	})
}

func (r *reviewRepo) GetProductRatingStats(ctx context.Context, tenantID, productID uuid.UUID) (*model.ProductRating, error) {
	type row struct {
		Rating int
		Count  int
	}
	var rows []row
	if err := r.db.WithContext(ctx).Table("shared.reviews").
		Select("rating, COUNT(*) as count").
		Where("tenant_id = ? AND product_id = ? AND status = ?", tenantID, productID, model.ReviewStatusApproved).
		Group("rating").Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("ReviewRepo.GetProductRatingStats: %w", err)
	}

	dist := map[int]int{1: 0, 2: 0, 3: 0, 4: 0, 5: 0}
	total := 0
	sum := 0
	for _, r := range rows {
		dist[r.Rating] = r.Count
		total += r.Count
		sum += r.Rating * r.Count
	}

	avg := 0.0
	if total > 0 {
		avg = float64(sum) / float64(total)
		// Round to 1 decimal
		avg = float64(int(avg*10+0.5)) / 10
	}

	return &model.ProductRating{
		ProductID:     productID,
		TenantID:      tenantID,
		AverageRating: avg,
		TotalReviews:  total,
		Distribution:  dist,
	}, nil
}
