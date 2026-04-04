package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/fashion-platform/cms-service/internal/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
)

type CMSRepository interface {
	CreateContent(ctx context.Context, c *model.Content) error
	GetContentByID(ctx context.Context, id bson.ObjectID) (*model.Content, error)
	GetContentBySlug(ctx context.Context, tenantID, slug string) (*model.Content, error)
	ListContent(ctx context.Context, tenantID, contentType, status string, limit, offset int) ([]model.Content, int64, error)
	UpdateContent(ctx context.Context, id bson.ObjectID, updates bson.M) error
	DeleteContent(ctx context.Context, id bson.ObjectID) error
	PublishContent(ctx context.Context, id bson.ObjectID) error

	CreateBanner(ctx context.Context, b *model.Banner) error
	GetBannerByID(ctx context.Context, id bson.ObjectID) (*model.Banner, error)
	ListBanners(ctx context.Context, tenantID, placement string, activeOnly bool) ([]model.Banner, error)
	UpdateBanner(ctx context.Context, id bson.ObjectID, updates bson.M) error
	DeleteBanner(ctx context.Context, id bson.ObjectID) error

	CreateMenu(ctx context.Context, m *model.Menu) error
	GetMenuBySlug(ctx context.Context, tenantID, slug string) (*model.Menu, error)
	ListMenus(ctx context.Context, tenantID string) ([]model.Menu, error)
	UpdateMenu(ctx context.Context, id bson.ObjectID, updates bson.M) error
	DeleteMenu(ctx context.Context, id bson.ObjectID) error
}

type cmsRepo struct {
	contents *mongo.Collection
	banners  *mongo.Collection
	menus    *mongo.Collection
	log      *zap.Logger
}

func NewCMSRepository(db *mongo.Database, log *zap.Logger) CMSRepository {
	r := &cmsRepo{
		contents: db.Collection("cms_contents"),
		banners:  db.Collection("cms_banners"),
		menus:    db.Collection("cms_menus"),
		log:      log,
	}
	r.ensureIndexes(context.Background())
	return r
}

func (r *cmsRepo) ensureIndexes(ctx context.Context) {
	r.contents.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "slug", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "type", Value: 1}, {Key: "status", Value: 1}}},
	})
	r.banners.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "placement", Value: 1}, {Key: "sort_order", Value: 1}}},
	})
	r.menus.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "slug", Value: 1}}, Options: options.Index().SetUnique(true)},
	})
}

func (r *cmsRepo) CreateContent(ctx context.Context, c *model.Content) error {
	_, err := r.contents.InsertOne(ctx, c)
	return err
}

func (r *cmsRepo) GetContentByID(ctx context.Context, id bson.ObjectID) (*model.Content, error) {
	var c model.Content
	err := r.contents.FindOne(ctx, bson.M{"_id": id}).Decode(&c)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &c, err
}

func (r *cmsRepo) GetContentBySlug(ctx context.Context, tenantID, slug string) (*model.Content, error) {
	var c model.Content
	err := r.contents.FindOne(ctx, bson.M{"tenant_id": tenantID, "slug": slug}).Decode(&c)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &c, err
}

func (r *cmsRepo) ListContent(ctx context.Context, tenantID, contentType, status string, limit, offset int) ([]model.Content, int64, error) {
	filter := bson.M{"tenant_id": tenantID}
	if contentType != "" {
		filter["type"] = contentType
	}
	if status != "" {
		filter["status"] = status
	}
	total, _ := r.contents.CountDocuments(ctx, filter)
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetLimit(int64(limit)).SetSkip(int64(offset))
	cursor, err := r.contents.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("CMSRepo.ListContent: %w", err)
	}
	defer cursor.Close(ctx)
	var contents []model.Content
	cursor.All(ctx, &contents)
	return contents, total, nil
}

func (r *cmsRepo) UpdateContent(ctx context.Context, id bson.ObjectID, updates bson.M) error {
	updates["updated_at"] = time.Now()
	_, err := r.contents.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": updates})
	return err
}

func (r *cmsRepo) DeleteContent(ctx context.Context, id bson.ObjectID) error {
	_, err := r.contents.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *cmsRepo) PublishContent(ctx context.Context, id bson.ObjectID) error {
	now := time.Now()
	_, err := r.contents.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{
		"status":       model.StatusPublished,
		"published_at": now,
		"updated_at":   now,
	}})
	return err
}

func (r *cmsRepo) CreateBanner(ctx context.Context, b *model.Banner) error {
	_, err := r.banners.InsertOne(ctx, b)
	return err
}

func (r *cmsRepo) GetBannerByID(ctx context.Context, id bson.ObjectID) (*model.Banner, error) {
	var b model.Banner
	err := r.banners.FindOne(ctx, bson.M{"_id": id}).Decode(&b)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &b, err
}

func (r *cmsRepo) ListBanners(ctx context.Context, tenantID, placement string, activeOnly bool) ([]model.Banner, error) {
	filter := bson.M{"tenant_id": tenantID}
	if placement != "" {
		filter["placement"] = placement
	}
	if activeOnly {
		filter["is_active"] = true
	}
	opts := options.Find().SetSort(bson.D{{Key: "sort_order", Value: 1}})
	cursor, err := r.banners.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("CMSRepo.ListBanners: %w", err)
	}
	defer cursor.Close(ctx)
	var banners []model.Banner
	cursor.All(ctx, &banners)
	return banners, nil
}

func (r *cmsRepo) UpdateBanner(ctx context.Context, id bson.ObjectID, updates bson.M) error {
	updates["updated_at"] = time.Now()
	_, err := r.banners.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": updates})
	return err
}

func (r *cmsRepo) DeleteBanner(ctx context.Context, id bson.ObjectID) error {
	_, err := r.banners.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *cmsRepo) CreateMenu(ctx context.Context, m *model.Menu) error {
	_, err := r.menus.InsertOne(ctx, m)
	return err
}

func (r *cmsRepo) GetMenuBySlug(ctx context.Context, tenantID, slug string) (*model.Menu, error) {
	var m model.Menu
	err := r.menus.FindOne(ctx, bson.M{"tenant_id": tenantID, "slug": slug}).Decode(&m)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &m, err
}

func (r *cmsRepo) ListMenus(ctx context.Context, tenantID string) ([]model.Menu, error) {
	cursor, err := r.menus.Find(ctx, bson.M{"tenant_id": tenantID, "is_active": true})
	if err != nil {
		return nil, fmt.Errorf("CMSRepo.ListMenus: %w", err)
	}
	defer cursor.Close(ctx)
	var menus []model.Menu
	cursor.All(ctx, &menus)
	return menus, nil
}

func (r *cmsRepo) UpdateMenu(ctx context.Context, id bson.ObjectID, updates bson.M) error {
	updates["updated_at"] = time.Now()
	_, err := r.menus.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": updates})
	return err
}

func (r *cmsRepo) DeleteMenu(ctx context.Context, id bson.ObjectID) error {
	_, err := r.menus.DeleteOne(ctx, bson.M{"_id": id})
	return err
}
