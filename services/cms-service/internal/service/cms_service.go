package service

import (
	"context"
	"fmt"
	"time"

	"github.com/fashion-platform/cms-service/internal/model"
	"github.com/fashion-platform/cms-service/internal/repository"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/zap"
)

type CMSService interface {
	CreateContent(ctx context.Context, tenantID, authorID string, req *model.CreateContentRequest) (*model.Content, error)
	GetContent(ctx context.Context, tenantID, id string) (*model.Content, error)
	GetContentBySlug(ctx context.Context, tenantID, slug string) (*model.Content, error)
	ListContent(ctx context.Context, tenantID, contentType, status string, limit, offset int) ([]model.Content, int64, error)
	UpdateContent(ctx context.Context, tenantID, id string, req *model.UpdateContentRequest) (*model.Content, error)
	PublishContent(ctx context.Context, tenantID, id string) (*model.Content, error)
	DeleteContent(ctx context.Context, tenantID, id string) error

	CreateBanner(ctx context.Context, tenantID string, req *model.CreateBannerRequest) (*model.Banner, error)
	GetBanner(ctx context.Context, id string) (*model.Banner, error)
	ListBanners(ctx context.Context, tenantID, placement string, activeOnly bool) ([]model.Banner, error)
	ToggleBanner(ctx context.Context, tenantID, id string, active bool) (*model.Banner, error)
	DeleteBanner(ctx context.Context, tenantID, id string) error

	CreateMenu(ctx context.Context, tenantID string, req *model.CreateMenuRequest) (*model.Menu, error)
	GetMenuBySlug(ctx context.Context, tenantID, slug string) (*model.Menu, error)
	ListMenus(ctx context.Context, tenantID string) ([]model.Menu, error)
	UpdateMenu(ctx context.Context, tenantID, id string, req *model.CreateMenuRequest) (*model.Menu, error)
	DeleteMenu(ctx context.Context, tenantID, id string) error
}

type cmsService struct {
	repo repository.CMSRepository
	log  *zap.Logger
}

func NewCMSService(repo repository.CMSRepository, log *zap.Logger) CMSService {
	return &cmsService{repo: repo, log: log}
}

func (s *cmsService) CreateContent(ctx context.Context, tenantID, authorID string, req *model.CreateContentRequest) (*model.Content, error) {
	existing, _ := s.repo.GetContentBySlug(ctx, tenantID, req.Slug)
	if existing != nil {
		return nil, fmt.Errorf("content with slug '%s' already exists", req.Slug)
	}
	tags := req.Tags
	if tags == nil {
		tags = []string{}
	}
	metadata := req.Metadata
	if metadata == nil {
		metadata = map[string]interface{}{}
	}
	c := &model.Content{
		ID:        bson.NewObjectID(),
		TenantID:  tenantID,
		Type:      req.Type,
		Slug:      req.Slug,
		Title:     req.Title,
		Body:      req.Body,
		Excerpt:   req.Excerpt,
		Status:    model.StatusDraft,
		Tags:      tags,
		Metadata:  metadata,
		AuthorID:  authorID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.repo.CreateContent(ctx, c); err != nil {
		return nil, fmt.Errorf("CMSService.CreateContent: %w", err)
	}
	return c, nil
}

func (s *cmsService) GetContent(ctx context.Context, tenantID, id string) (*model.Content, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid content id")
	}
	c, err := s.repo.GetContentByID(ctx, oid)
	if err != nil {
		return nil, fmt.Errorf("CMSService.GetContent: %w", err)
	}
	if c == nil || c.TenantID != tenantID {
		return nil, nil
	}
	return c, nil
}

func (s *cmsService) GetContentBySlug(ctx context.Context, tenantID, slug string) (*model.Content, error) {
	c, err := s.repo.GetContentBySlug(ctx, tenantID, slug)
	if err != nil {
		return nil, fmt.Errorf("CMSService.GetContentBySlug: %w", err)
	}
	return c, nil
}

func (s *cmsService) ListContent(ctx context.Context, tenantID, contentType, status string, limit, offset int) ([]model.Content, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	contents, total, err := s.repo.ListContent(ctx, tenantID, contentType, status, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("CMSService.ListContent: %w", err)
	}
	if contents == nil {
		contents = []model.Content{}
	}
	return contents, total, nil
}

func (s *cmsService) UpdateContent(ctx context.Context, tenantID, id string, req *model.UpdateContentRequest) (*model.Content, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid content id")
	}
	updates := bson.M{}
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Body != "" {
		updates["body"] = req.Body
	}
	if req.Excerpt != "" {
		updates["excerpt"] = req.Excerpt
	}
	if req.Tags != nil {
		updates["tags"] = req.Tags
	}
	if req.Metadata != nil {
		updates["metadata"] = req.Metadata
	}
	if req.Status != "" {
		updates["status"] = req.Status
		if req.Status == model.StatusPublished {
			now := time.Now()
			updates["published_at"] = now
		}
	}
	if err := s.repo.UpdateContent(ctx, oid, updates); err != nil {
		return nil, fmt.Errorf("CMSService.UpdateContent: %w", err)
	}
	return s.GetContent(ctx, tenantID, id)
}

func (s *cmsService) PublishContent(ctx context.Context, tenantID, id string) (*model.Content, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid content id")
	}
	if err := s.repo.PublishContent(ctx, oid); err != nil {
		return nil, fmt.Errorf("CMSService.PublishContent: %w", err)
	}
	return s.GetContent(ctx, tenantID, id)
}

func (s *cmsService) DeleteContent(ctx context.Context, tenantID, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid content id")
	}
	return s.repo.DeleteContent(ctx, oid)
}

func (s *cmsService) CreateBanner(ctx context.Context, tenantID string, req *model.CreateBannerRequest) (*model.Banner, error) {
	b := &model.Banner{
		ID:        bson.NewObjectID(),
		TenantID:  tenantID,
		Title:     req.Title,
		ImageURL:  req.ImageURL,
		MobileURL: req.MobileURL,
		LinkURL:   req.LinkURL,
		Placement: req.Placement,
		SortOrder: req.SortOrder,
		IsActive:  true,
		StartsAt:  req.StartsAt,
		EndsAt:    req.EndsAt,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.repo.CreateBanner(ctx, b); err != nil {
		return nil, fmt.Errorf("CMSService.CreateBanner: %w", err)
	}
	return b, nil
}

func (s *cmsService) GetBanner(ctx context.Context, id string) (*model.Banner, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid banner id")
	}
	return s.repo.GetBannerByID(ctx, oid)
}

func (s *cmsService) ListBanners(ctx context.Context, tenantID, placement string, activeOnly bool) ([]model.Banner, error) {
	banners, err := s.repo.ListBanners(ctx, tenantID, placement, activeOnly)
	if err != nil {
		return nil, fmt.Errorf("CMSService.ListBanners: %w", err)
	}
	if banners == nil {
		banners = []model.Banner{}
	}
	return banners, nil
}

func (s *cmsService) ToggleBanner(ctx context.Context, tenantID, id string, active bool) (*model.Banner, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid banner id")
	}
	if err := s.repo.UpdateBanner(ctx, oid, bson.M{"is_active": active}); err != nil {
		return nil, fmt.Errorf("CMSService.ToggleBanner: %w", err)
	}
	return s.repo.GetBannerByID(ctx, oid)
}

func (s *cmsService) DeleteBanner(ctx context.Context, tenantID, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid banner id")
	}
	return s.repo.DeleteBanner(ctx, oid)
}

func (s *cmsService) CreateMenu(ctx context.Context, tenantID string, req *model.CreateMenuRequest) (*model.Menu, error) {
	items := req.Items
	if items == nil {
		items = []model.MenuItem{}
	}
	m := &model.Menu{
		ID:        bson.NewObjectID(),
		TenantID:  tenantID,
		Name:      req.Name,
		Slug:      req.Slug,
		Items:     items,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.repo.CreateMenu(ctx, m); err != nil {
		return nil, fmt.Errorf("CMSService.CreateMenu: %w", err)
	}
	return m, nil
}

func (s *cmsService) GetMenuBySlug(ctx context.Context, tenantID, slug string) (*model.Menu, error) {
	return s.repo.GetMenuBySlug(ctx, tenantID, slug)
}

func (s *cmsService) ListMenus(ctx context.Context, tenantID string) ([]model.Menu, error) {
	menus, err := s.repo.ListMenus(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("CMSService.ListMenus: %w", err)
	}
	if menus == nil {
		menus = []model.Menu{}
	}
	return menus, nil
}

func (s *cmsService) UpdateMenu(ctx context.Context, tenantID, id string, req *model.CreateMenuRequest) (*model.Menu, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid menu id")
	}
	updates := bson.M{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Items != nil {
		updates["items"] = req.Items
	}
	if err := s.repo.UpdateMenu(ctx, oid, updates); err != nil {
		return nil, fmt.Errorf("CMSService.UpdateMenu: %w", err)
	}
	return s.repo.GetMenuBySlug(ctx, tenantID, req.Slug)
}

func (s *cmsService) DeleteMenu(ctx context.Context, tenantID, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid menu id")
	}
	return s.repo.DeleteMenu(ctx, oid)
}
