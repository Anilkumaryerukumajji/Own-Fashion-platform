package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/fashion-platform/recommendation-service/internal/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
)

type RecommendationRepository interface {
	TrackEvent(ctx context.Context, event *model.UserEvent) error
	GetUserEvents(ctx context.Context, tenantID, userID string, limit int) ([]model.UserEvent, error)
	GetTopProducts(ctx context.Context, tenantID string, limit int) ([]model.Recommendation, error)
	GetUserAffinities(ctx context.Context, tenantID, userID string, limit int) ([]model.ProductAffinity, error)
	UpsertAffinity(ctx context.Context, aff *model.ProductAffinity) error
	GetSimilarByCategory(ctx context.Context, tenantID, category, excludeProductID string, limit int) ([]model.Recommendation, error)
	GetSimilarByBrand(ctx context.Context, tenantID, brand, excludeProductID string, limit int) ([]model.Recommendation, error)
	GetTrendingProducts(ctx context.Context, tenantID string, since time.Time, limit int) ([]model.Recommendation, error)
}

type recommendationRepo struct {
	events     *mongo.Collection
	affinities *mongo.Collection
	log        *zap.Logger
}

func NewRecommendationRepository(db *mongo.Database, log *zap.Logger) RecommendationRepository {
	r := &recommendationRepo{
		events:     db.Collection("user_events"),
		affinities: db.Collection("product_affinities"),
		log:        log,
	}
	r.ensureIndexes(context.Background())
	return r
}

func (r *recommendationRepo) ensureIndexes(ctx context.Context) {
	// Events indexes
	r.events.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "user_id", Value: 1}, {Key: "created_at", Value: -1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "product_id", Value: 1}, {Key: "event_type", Value: 1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "category", Value: 1}, {Key: "created_at", Value: -1}}},
		{Keys: bson.D{{Key: "created_at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(90 * 24 * 3600)}, // TTL 90 days
	})
	// Affinity indexes
	r.affinities.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "user_id", Value: 1}, {Key: "score", Value: -1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "product_id", Value: 1}}},
	})
}

func (r *recommendationRepo) TrackEvent(ctx context.Context, event *model.UserEvent) error {
	_, err := r.events.InsertOne(ctx, event)
	if err != nil {
		return fmt.Errorf("RecommendationRepo.TrackEvent: %w", err)
	}
	return nil
}

func (r *recommendationRepo) GetUserEvents(ctx context.Context, tenantID, userID string, limit int) ([]model.UserEvent, error) {
	filter := bson.D{{Key: "tenant_id", Value: tenantID}, {Key: "user_id", Value: userID}}
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetLimit(int64(limit))
	cursor, err := r.events.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("RecommendationRepo.GetUserEvents: %w", err)
	}
	defer cursor.Close(ctx)
	var events []model.UserEvent
	if err := cursor.All(ctx, &events); err != nil {
		return nil, fmt.Errorf("RecommendationRepo.GetUserEvents decode: %w", err)
	}
	return events, nil
}

func (r *recommendationRepo) UpsertAffinity(ctx context.Context, aff *model.ProductAffinity) error {
	filter := bson.D{
		{Key: "tenant_id", Value: aff.TenantID},
		{Key: "user_id", Value: aff.UserID},
		{Key: "product_id", Value: aff.ProductID},
	}
	update := bson.D{{Key: "$set", Value: bson.D{
		{Key: "score", Value: aff.Score},
		{Key: "updated_at", Value: aff.UpdatedAt},
	}}, {Key: "$setOnInsert", Value: bson.D{
		{Key: "tenant_id", Value: aff.TenantID},
		{Key: "user_id", Value: aff.UserID},
		{Key: "product_id", Value: aff.ProductID},
	}}}
	opts := options.UpdateOne().SetUpsert(true)
	_, err := r.affinities.UpdateOne(ctx, filter, update, opts)
	return err
}

func (r *recommendationRepo) GetUserAffinities(ctx context.Context, tenantID, userID string, limit int) ([]model.ProductAffinity, error) {
	filter := bson.D{{Key: "tenant_id", Value: tenantID}, {Key: "user_id", Value: userID}}
	opts := options.Find().SetSort(bson.D{{Key: "score", Value: -1}}).SetLimit(int64(limit))
	cursor, err := r.affinities.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("RecommendationRepo.GetUserAffinities: %w", err)
	}
	defer cursor.Close(ctx)
	var affinities []model.ProductAffinity
	if err := cursor.All(ctx, &affinities); err != nil {
		return nil, fmt.Errorf("RecommendationRepo.GetUserAffinities decode: %w", err)
	}
	return affinities, nil
}

func (r *recommendationRepo) GetTopProducts(ctx context.Context, tenantID string, limit int) ([]model.Recommendation, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.D{{Key: "tenant_id", Value: tenantID}}}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$product_id"},
			{Key: "total_score", Value: bson.D{{Key: "$sum", Value: "$score"}}},
			{Key: "event_count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
		{{Key: "$sort", Value: bson.D{{Key: "total_score", Value: -1}}}},
		{{Key: "$limit", Value: limit}},
	}
	cursor, err := r.events.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("RecommendationRepo.GetTopProducts: %w", err)
	}
	defer cursor.Close(ctx)
	var results []struct {
		ProductID  string  `bson:"_id"`
		TotalScore float64 `bson:"total_score"`
	}
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}
	recs := make([]model.Recommendation, 0, len(results))
	for _, r := range results {
		recs = append(recs, model.Recommendation{
			ProductID: r.ProductID,
			Score:     r.TotalScore,
			Reason:    "trending",
		})
	}
	return recs, nil
}

func (r *recommendationRepo) GetSimilarByCategory(ctx context.Context, tenantID, category, excludeProductID string, limit int) ([]model.Recommendation, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.D{
			{Key: "tenant_id", Value: tenantID},
			{Key: "category", Value: category},
			{Key: "product_id", Value: bson.D{{Key: "$ne", Value: excludeProductID}}},
		}}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$product_id"},
			{Key: "total_score", Value: bson.D{{Key: "$sum", Value: "$score"}}},
		}}},
		{{Key: "$sort", Value: bson.D{{Key: "total_score", Value: -1}}}},
		{{Key: "$limit", Value: limit}},
	}
	cursor, err := r.events.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("RecommendationRepo.GetSimilarByCategory: %w", err)
	}
	defer cursor.Close(ctx)
	var results []struct {
		ProductID  string  `bson:"_id"`
		TotalScore float64 `bson:"total_score"`
	}
	cursor.All(ctx, &results)
	recs := make([]model.Recommendation, 0, len(results))
	for _, r := range results {
		recs = append(recs, model.Recommendation{ProductID: r.ProductID, Score: r.TotalScore, Reason: "similar_category"})
	}
	return recs, nil
}

func (r *recommendationRepo) GetSimilarByBrand(ctx context.Context, tenantID, brand, excludeProductID string, limit int) ([]model.Recommendation, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.D{
			{Key: "tenant_id", Value: tenantID},
			{Key: "brand", Value: brand},
			{Key: "product_id", Value: bson.D{{Key: "$ne", Value: excludeProductID}}},
		}}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$product_id"},
			{Key: "total_score", Value: bson.D{{Key: "$sum", Value: "$score"}}},
		}}},
		{{Key: "$sort", Value: bson.D{{Key: "total_score", Value: -1}}}},
		{{Key: "$limit", Value: limit}},
	}
	cursor, err := r.events.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("RecommendationRepo.GetSimilarByBrand: %w", err)
	}
	defer cursor.Close(ctx)
	var results []struct {
		ProductID  string  `bson:"_id"`
		TotalScore float64 `bson:"total_score"`
	}
	cursor.All(ctx, &results)
	recs := make([]model.Recommendation, 0, len(results))
	for _, r := range results {
		recs = append(recs, model.Recommendation{ProductID: r.ProductID, Score: r.TotalScore, Reason: "similar_brand"})
	}
	return recs, nil
}

func (r *recommendationRepo) GetTrendingProducts(ctx context.Context, tenantID string, since time.Time, limit int) ([]model.Recommendation, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.D{
			{Key: "tenant_id", Value: tenantID},
			{Key: "created_at", Value: bson.D{{Key: "$gte", Value: since}}},
		}}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$product_id"},
			{Key: "total_score", Value: bson.D{{Key: "$sum", Value: "$score"}}},
			{Key: "unique_users", Value: bson.D{{Key: "$addToSet", Value: "$user_id"}}},
		}}},
		{{Key: "$addFields", Value: bson.D{
			{Key: "unique_user_count", Value: bson.D{{Key: "$size", Value: "$unique_users"}}},
		}}},
		{{Key: "$sort", Value: bson.D{{Key: "total_score", Value: -1}}}},
		{{Key: "$limit", Value: limit}},
	}
	cursor, err := r.events.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("RecommendationRepo.GetTrendingProducts: %w", err)
	}
	defer cursor.Close(ctx)
	var results []struct {
		ProductID   string  `bson:"_id"`
		TotalScore  float64 `bson:"total_score"`
		UniqueUsers int     `bson:"unique_user_count"`
	}
	cursor.All(ctx, &results)
	recs := make([]model.Recommendation, 0, len(results))
	for _, r := range results {
		recs = append(recs, model.Recommendation{ProductID: r.ProductID, Score: r.TotalScore, Reason: "trending"})
	}
	return recs, nil
}
