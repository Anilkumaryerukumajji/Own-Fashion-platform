package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fashion-platform/auth-service/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuthRepository interface {
	CreateUser(ctx context.Context, u *model.UserCredential) error
	GetUserByEmail(ctx context.Context, tenantID uuid.UUID, email string) (*model.UserCredential, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*model.UserCredential, error)
	IncrementFailedAttempts(ctx context.Context, id uuid.UUID) error
	LockUser(ctx context.Context, id uuid.UUID, until time.Time) error
	ResetFailedAttempts(ctx context.Context, id uuid.UUID) error
	SaveRefreshToken(ctx context.Context, rt *model.RefreshToken) error
	GetRefreshToken(ctx context.Context, tokenHash string) (*model.RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, tokenHash string) error
	RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error
}

type authRepo struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &authRepo{db: db}
}

func (r *authRepo) CreateUser(ctx context.Context, u *model.UserCredential) error {
	if err := r.db.WithContext(ctx).Table("shared.user_credentials").Create(u).Error; err != nil {
		return fmt.Errorf("AuthRepo.CreateUser: %w", err)
	}
	return nil
}

func (r *authRepo) GetUserByEmail(ctx context.Context, tenantID uuid.UUID, email string) (*model.UserCredential, error) {
	var u model.UserCredential
	err := r.db.WithContext(ctx).
		Table("shared.user_credentials").
		Where("tenant_id = ? AND email = ? AND deleted_at IS NULL", tenantID, email).
		First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("AuthRepo.GetUserByEmail: %w", err)
	}
	return &u, nil
}

func (r *authRepo) GetUserByID(ctx context.Context, id uuid.UUID) (*model.UserCredential, error) {
	var u model.UserCredential
	err := r.db.WithContext(ctx).
		Table("shared.user_credentials").
		Where("id = ? AND deleted_at IS NULL", id).
		First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("AuthRepo.GetUserByID: %w", err)
	}
	return &u, nil
}

func (r *authRepo) IncrementFailedAttempts(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Table("shared.user_credentials").
		Where("id = ?", id).
		UpdateColumn("failed_attempts", gorm.Expr("failed_attempts + 1")).Error
}

func (r *authRepo) LockUser(ctx context.Context, id uuid.UUID, until time.Time) error {
	return r.db.WithContext(ctx).
		Table("shared.user_credentials").
		Where("id = ?", id).
		Updates(map[string]interface{}{"locked_until": until, "failed_attempts": 0}).Error
}

func (r *authRepo) ResetFailedAttempts(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Table("shared.user_credentials").
		Where("id = ?", id).
		Updates(map[string]interface{}{"failed_attempts": 0, "locked_until": nil}).Error
}

func (r *authRepo) SaveRefreshToken(ctx context.Context, rt *model.RefreshToken) error {
	if err := r.db.WithContext(ctx).Table("shared.refresh_tokens").Create(rt).Error; err != nil {
		return fmt.Errorf("AuthRepo.SaveRefreshToken: %w", err)
	}
	return nil
}

func (r *authRepo) GetRefreshToken(ctx context.Context, tokenHash string) (*model.RefreshToken, error) {
	var rt model.RefreshToken
	err := r.db.WithContext(ctx).
		Table("shared.refresh_tokens").
		Where("token_hash = ? AND revoked_at IS NULL AND expires_at > NOW()", tokenHash).
		First(&rt).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("AuthRepo.GetRefreshToken: %w", err)
	}
	return &rt, nil
}

func (r *authRepo) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	return r.db.WithContext(ctx).
		Table("shared.refresh_tokens").
		Where("token_hash = ?", tokenHash).
		UpdateColumn("revoked_at", time.Now()).Error
}

func (r *authRepo) RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Table("shared.refresh_tokens").
		Where("user_id = ? AND revoked_at IS NULL", userID).
		UpdateColumn("revoked_at", time.Now()).Error
}