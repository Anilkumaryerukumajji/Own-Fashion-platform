package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fashion-platform/user-service/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository interface {
	CreateUser(ctx context.Context, u *model.User) error
	GetUserByAuthID(ctx context.Context, authID uuid.UUID) (*model.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error)
	UpdateUser(ctx context.Context, u *model.User) error

	CreateAddress(ctx context.Context, a *model.Address) error
	GetAddressByID(ctx context.Context, id, userID uuid.UUID) (*model.Address, error)
	ListAddresses(ctx context.Context, userID uuid.UUID) ([]*model.Address, error)
	UpdateAddress(ctx context.Context, a *model.Address) error
	DeleteAddress(ctx context.Context, id, userID uuid.UUID) error
	ClearDefaultAddress(ctx context.Context, userID uuid.UUID) error
	SetDefaultAddress(ctx context.Context, id, userID uuid.UUID) error
}

type userRepo struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepo{db: db}
}

func (r *userRepo) CreateUser(ctx context.Context, u *model.User) error {
	if err := r.db.WithContext(ctx).Table("shared.users").Create(u).Error; err != nil {
		return fmt.Errorf("UserRepo.CreateUser: %w", err)
	}
	return nil
}

func (r *userRepo) GetUserByAuthID(ctx context.Context, authID uuid.UUID) (*model.User, error) {
	var u model.User
	err := r.db.WithContext(ctx).Table("shared.users").
		Where("auth_id = ? AND deleted_at IS NULL", authID).
		First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("UserRepo.GetUserByAuthID: %w", err)
	}
	return &u, nil
}

func (r *userRepo) GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	var u model.User
	err := r.db.WithContext(ctx).Table("shared.users").
		Where("id = ? AND deleted_at IS NULL", id).
		First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("UserRepo.GetUserByID: %w", err)
	}
	return &u, nil
}

func (r *userRepo) UpdateUser(ctx context.Context, u *model.User) error {
	if err := r.db.WithContext(ctx).Table("shared.users").
		Where("id = ?", u.ID).
		Updates(u).Error; err != nil {
		return fmt.Errorf("UserRepo.UpdateUser: %w", err)
	}
	return nil
}

func (r *userRepo) CreateAddress(ctx context.Context, a *model.Address) error {
	if err := r.db.WithContext(ctx).Table("shared.addresses").Create(a).Error; err != nil {
		return fmt.Errorf("UserRepo.CreateAddress: %w", err)
	}
	return nil
}

func (r *userRepo) GetAddressByID(ctx context.Context, id, userID uuid.UUID) (*model.Address, error) {
	var a model.Address
	err := r.db.WithContext(ctx).Table("shared.addresses").
		Where("id = ? AND user_id = ?", id, userID).
		First(&a).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("UserRepo.GetAddressByID: %w", err)
	}
	return &a, nil
}

func (r *userRepo) ListAddresses(ctx context.Context, userID uuid.UUID) ([]*model.Address, error) {
	var addresses []*model.Address
	if err := r.db.WithContext(ctx).Table("shared.addresses").
		Where("user_id = ?", userID).
		Order("is_default DESC, created_at ASC").
		Find(&addresses).Error; err != nil {
		return nil, fmt.Errorf("UserRepo.ListAddresses: %w", err)
	}
	return addresses, nil
}

func (r *userRepo) UpdateAddress(ctx context.Context, a *model.Address) error {
	if err := r.db.WithContext(ctx).Table("shared.addresses").
		Where("id = ? AND user_id = ?", a.ID, a.UserID).
		Updates(a).Error; err != nil {
		return fmt.Errorf("UserRepo.UpdateAddress: %w", err)
	}
	return nil
}

func (r *userRepo) DeleteAddress(ctx context.Context, id, userID uuid.UUID) error {
	if err := r.db.WithContext(ctx).Table("shared.addresses").
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&model.Address{}).Error; err != nil {
		return fmt.Errorf("UserRepo.DeleteAddress: %w", err)
	}
	return nil
}

func (r *userRepo) ClearDefaultAddress(ctx context.Context, userID uuid.UUID) error {
	return r.db.WithContext(ctx).Table("shared.addresses").
		Where("user_id = ?", userID).
		Update("is_default", false).Error
}

func (r *userRepo) SetDefaultAddress(ctx context.Context, id, userID uuid.UUID) error {
	return r.db.WithContext(ctx).Table("shared.addresses").
		Where("id = ? AND user_id = ?", id, userID).
		Updates(map[string]interface{}{
			"is_default": true,
			"updated_at": time.Now(),
		}).Error
}