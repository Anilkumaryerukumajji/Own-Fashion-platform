package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	ReviewStatusPending  = "pending"
	ReviewStatusApproved = "approved"
	ReviewStatusRejected = "rejected"
)

type Review struct {
	ID          uuid.UUID  `json:"id"           db:"id"`
	TenantID    uuid.UUID  `json:"tenant_id"    db:"tenant_id"`
	ProductID   uuid.UUID  `json:"product_id"   db:"product_id"`
	UserID      uuid.UUID  `json:"user_id"      db:"user_id"`
	OrderID     *uuid.UUID `json:"order_id"     db:"order_id"`
	Rating      int        `json:"rating"       db:"rating"`
	Title       string     `json:"title"        db:"title"`
	Body        string     `json:"body"         db:"body"`
	Status      string     `json:"status"       db:"status"`
	IsVerified  bool       `json:"is_verified"  db:"is_verified"`
	HelpfulCount int       `json:"helpful_count" db:"helpful_count"`
	CreatedAt   time.Time  `json:"created_at"   db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"   db:"updated_at"`
}

type ReviewImage struct {
	ID        uuid.UUID `json:"id"         db:"id"`
	ReviewID  uuid.UUID `json:"review_id"  db:"review_id"`
	URL       string    `json:"url"        db:"url"`
	SortOrder int       `json:"sort_order" db:"sort_order"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type ReviewVote struct {
	ID        uuid.UUID `json:"id"         db:"id"`
	ReviewID  uuid.UUID `json:"review_id"  db:"review_id"`
	UserID    uuid.UUID `json:"user_id"    db:"user_id"`
	Helpful   bool      `json:"helpful"    db:"helpful"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type ProductRating struct {
	ProductID    uuid.UUID      `json:"product_id"`
	TenantID     uuid.UUID      `json:"tenant_id"`
	AverageRating float64       `json:"average_rating"`
	TotalReviews  int           `json:"total_reviews"`
	Distribution  map[int]int   `json:"distribution"`
}

type CreateReviewRequest struct {
	ProductID string   `json:"product_id" binding:"required,uuid"`
	OrderID   string   `json:"order_id"   binding:"omitempty,uuid"`
	Rating    int      `json:"rating"     binding:"required,min=1,max=5"`
	Title     string   `json:"title"      binding:"required,max=200"`
	Body      string   `json:"body"       binding:"required,min=10"`
	ImageURLs []string `json:"image_urls" binding:"omitempty"`
}

type UpdateReviewRequest struct {
	Rating int    `json:"rating" binding:"omitempty,min=1,max=5"`
	Title  string `json:"title"  binding:"omitempty,max=200"`
	Body   string `json:"body"   binding:"omitempty,min=10"`
}

type ModerateReviewRequest struct {
	Status string `json:"status" binding:"required,oneof=approved rejected"`
	Reason string `json:"reason" binding:"omitempty"`
}

type VoteRequest struct {
	Helpful bool `json:"helpful"`
}

type ReviewResponse struct {
	ID           uuid.UUID     `json:"id"`
	TenantID     uuid.UUID     `json:"tenant_id"`
	ProductID    uuid.UUID     `json:"product_id"`
	UserID       uuid.UUID     `json:"user_id"`
	OrderID      *uuid.UUID    `json:"order_id"`
	Rating       int           `json:"rating"`
	Title        string        `json:"title"`
	Body         string        `json:"body"`
	Status       string        `json:"status"`
	IsVerified   bool          `json:"is_verified"`
	HelpfulCount int           `json:"helpful_count"`
	Images       []ReviewImage `json:"images"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}
