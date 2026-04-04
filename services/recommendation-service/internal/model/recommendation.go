package model

import (
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// User behaviour event stored in MongoDB
type UserEvent struct {
	ID        bson.ObjectID `bson:"_id,omitempty"  json:"id"`
	TenantID  string        `bson:"tenant_id"      json:"tenant_id"`
	UserID    string        `bson:"user_id"        json:"user_id"`
	ProductID string        `bson:"product_id"     json:"product_id"`
	EventType string        `bson:"event_type"     json:"event_type"` // view, cart, purchase, wishlist
	Category  string        `bson:"category"       json:"category"`
	Brand     string        `bson:"brand"          json:"brand"`
	Score     float64       `bson:"score"          json:"score"`
	CreatedAt time.Time     `bson:"created_at"     json:"created_at"`
}

// Product affinity score per user
type ProductAffinity struct {
	ID        bson.ObjectID `bson:"_id,omitempty"  json:"id"`
	TenantID  string        `bson:"tenant_id"      json:"tenant_id"`
	UserID    string        `bson:"user_id"        json:"user_id"`
	ProductID string        `bson:"product_id"     json:"product_id"`
	Score     float64       `bson:"score"          json:"score"`
	UpdatedAt time.Time     `bson:"updated_at"     json:"updated_at"`
}

// Recommendation result
type Recommendation struct {
	ProductID string  `json:"product_id"`
	Score     float64 `json:"score"`
	Reason    string  `json:"reason"`
}

// Event scores
var EventScores = map[string]float64{
	"view":     1.0,
	"wishlist": 2.0,
	"cart":     3.0,
	"purchase": 5.0,
}

// Requests
type TrackEventRequest struct {
	ProductID string `json:"product_id" binding:"required"`
	EventType string `json:"event_type" binding:"required,oneof=view wishlist cart purchase"`
	Category  string `json:"category"   binding:"omitempty"`
	Brand     string `json:"brand"      binding:"omitempty"`
}

type GetRecommendationsRequest struct {
	Limit     int    `form:"limit"`
	ProductID string `form:"product_id"` // for similar items
}

type SimilarProductsRequest struct {
	Category string `form:"category"`
	Brand    string `form:"brand"`
	Limit    int    `form:"limit"`
}

type RecommendationResponse struct {
	UserID          string           `json:"user_id"`
	Recommendations []Recommendation `json:"recommendations"`
	Strategy        string           `json:"strategy"`
	TenantID        uuid.UUID        `json:"tenant_id"`
}
