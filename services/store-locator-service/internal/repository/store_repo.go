package repository

import (
	"context"
	"github.com/aurixya/fashion-platform/services/store-locator-service/internal/model"
	"gorm.io/gorm"
)

type StoreRepository interface {
	GetStores(ctx context.Context, tenantID string, page, limit int) ([]*model.Store, int64, error)
	GetStoreByID(ctx context.Context, id string) (*model.Store, error)
	CreateStore(ctx context.Context, store *model.Store) error
	UpdateStore(ctx context.Context, store *model.Store) error
	DeleteStore(ctx context.Context, id string) error
}

type storeRepo struct{ db *gorm.DB }

func NewStoreRepository(db *gorm.DB) StoreRepository {
	return &storeRepo{db: db}
}

func (r *storeRepo) GetStores(ctx context.Context, tenantID string, page, limit int) ([]*model.Store, int64, error) {
	var stores []*model.Store
	var total int64
	offset := (page - 1) * limit
	q := r.db.WithContext(ctx).Model(&model.Store{}).Where("tenant_id = ?", tenantID)
	q.Count(&total)
	err := q.Offset(offset).Limit(limit).Find(&stores).Error
	return stores, total, err
}

func (r *storeRepo) GetStoreByID(ctx context.Context, id string) (*model.Store, error) {
	var store model.Store
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&store).Error
	return &store, err
}

func (r *storeRepo) CreateStore(ctx context.Context, store *model.Store) error {
	return r.db.WithContext(ctx).Create(store).Error
}

func (r *storeRepo) UpdateStore(ctx context.Context, store *model.Store) error {
	return r.db.WithContext(ctx).Save(store).Error
}

func (r *storeRepo) DeleteStore(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Store{}).Error
}
