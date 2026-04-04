package service

import (
	"context"
	"github.com/aurixya/fashion-platform/services/store-locator-service/internal/model"
	"github.com/aurixya/fashion-platform/services/store-locator-service/internal/repository"
	"go.uber.org/zap"
)

type StoreService interface {
	GetStores(ctx context.Context, tenantID string, page, limit int) ([]*model.Store, int64, error)
	GetStoreByID(ctx context.Context, id string) (*model.Store, error)
	CreateStore(ctx context.Context, store *model.Store) error
	UpdateStore(ctx context.Context, store *model.Store) error
	DeleteStore(ctx context.Context, id string) error
}

type storeService struct {
	repo repository.StoreRepository
	log  *zap.Logger
}

func NewStoreService(repo repository.StoreRepository, log *zap.Logger) StoreService {
	return &storeService{repo: repo, log: log}
}

func (s *storeService) GetStores(ctx context.Context, tenantID string, page, limit int) ([]*model.Store, int64, error) {
	if page < 1 { page = 1 }
	if limit < 1 || limit > 100 { limit = 20 }
	return s.repo.GetStores(ctx, tenantID, page, limit)
}
func (s *storeService) GetStoreByID(ctx context.Context, id string) (*model.Store, error) {
	return s.repo.GetStoreByID(ctx, id)
}
func (s *storeService) CreateStore(ctx context.Context, store *model.Store) error {
	return s.repo.CreateStore(ctx, store)
}
func (s *storeService) UpdateStore(ctx context.Context, store *model.Store) error {
	return s.repo.UpdateStore(ctx, store)
}
func (s *storeService) DeleteStore(ctx context.Context, id string) error {
	return s.repo.DeleteStore(ctx, id)
}
