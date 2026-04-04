package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	domainerrors "github.com/fashion-platform/shared/errors"
	"github.com/fashion-platform/auth-service/internal/model"
	"github.com/fashion-platform/auth-service/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(ctx context.Context, req *model.RegisterRequest) (*model.AuthResponse, error)
	Login(ctx context.Context, req *model.LoginRequest) (*model.AuthResponse, error)
	RefreshTokens(ctx context.Context, rawRefreshToken string) (*model.TokenPair, error)
	Logout(ctx context.Context, rawRefreshToken string) error
	ValidateToken(ctx context.Context, tokenStr string) (*model.JWTClaims, error)
}

type authService struct {
	repo          repository.AuthRepository
	jwtSvc        JWTService
	logger        *zap.Logger
	bcryptCost    int
	refreshTTL    time.Duration
}

func NewAuthService(
	repo repository.AuthRepository,
	jwtSvc JWTService,
	logger *zap.Logger,
	bcryptCost int,
	refreshTTL time.Duration,
) AuthService {
	return &authService{
		repo:       repo,
		jwtSvc:     jwtSvc,
		logger:     logger,
		bcryptCost: bcryptCost,
		refreshTTL: refreshTTL,
	}
}

func (s *authService) Register(ctx context.Context, req *model.RegisterRequest) (*model.AuthResponse, error) {
	tenantID, err := uuid.Parse(req.TenantID)
	if err != nil {
		return nil, &domainerrors.ValidationError{Fields: map[string]string{"tenant_id": "invalid uuid"}}
	}

	// Check duplicate
	existing, err := s.repo.GetUserByEmail(ctx, tenantID, strings.ToLower(req.Email))
	if err != nil {
		return nil, fmt.Errorf("AuthService.Register: %w", err)
	}
	if existing != nil {
		return nil, &domainerrors.ConflictError{Resource: "user", Field: "email", Value: req.Email}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), s.bcryptCost)
	if err != nil {
		return nil, fmt.Errorf("AuthService.Register hash: %w", err)
	}

	role := req.Role
	if role == "" {
		role = "customer"
	}

	user := &model.UserCredential{
		ID:           uuid.New(),
		TenantID:     tenantID,
		Email:        strings.ToLower(req.Email),
		PasswordHash: string(hash),
		Role:         role,
		IsVerified:   false,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("AuthService.Register: %w", err)
	}

	tokens, err := s.generateAndSaveTokens(ctx, user)
	if err != nil {
		return nil, err
	}

	s.logger.Info("user_registered",
		zap.String("user_id", user.ID.String()),
		zap.String("tenant_id", tenantID.String()),
		zap.String("email", user.Email),
	)

	return &model.AuthResponse{
		User:   model.ToUserResponse(user),
		Tokens: tokens,
	}, nil
}

func (s *authService) Login(ctx context.Context, req *model.LoginRequest) (*model.AuthResponse, error) {
	tenantID, err := uuid.Parse(req.TenantID)
	if err != nil {
		return nil, &domainerrors.ValidationError{Fields: map[string]string{"tenant_id": "invalid uuid"}}
	}

	user, err := s.repo.GetUserByEmail(ctx, tenantID, strings.ToLower(req.Email))
	if err != nil {
		return nil, fmt.Errorf("AuthService.Login: %w", err)
	}

	// Always return same error — don't reveal if email exists
	if user == nil {
		return nil, &domainerrors.BusinessRuleError{Code: "INVALID_CREDENTIALS", Message: "invalid email or password"}
	}

	// Check lock
	if user.LockedUntil != nil && user.LockedUntil.After(time.Now()) {
		return nil, &domainerrors.BusinessRuleError{
			Code:    "ACCOUNT_LOCKED",
			Message: fmt.Sprintf("account locked until %s", user.LockedUntil.Format(time.RFC3339)),
		}
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		// Increment failed attempts
		_ = s.repo.IncrementFailedAttempts(ctx, user.ID)
		if user.FailedAttempts+1 >= 5 {
			lockUntil := time.Now().Add(30 * time.Minute)
			_ = s.repo.LockUser(ctx, user.ID, lockUntil)
			s.logger.Warn("user_account_locked",
				zap.String("user_id", user.ID.String()),
				zap.String("tenant_id", tenantID.String()),
			)
		}
		return nil, &domainerrors.BusinessRuleError{Code: "INVALID_CREDENTIALS", Message: "invalid email or password"}
	}

	// Reset failed attempts on success
	_ = s.repo.ResetFailedAttempts(ctx, user.ID)

	tokens, err := s.generateAndSaveTokens(ctx, user)
	if err != nil {
		return nil, err
	}

	s.logger.Info("user_login",
		zap.String("user_id", user.ID.String()),
		zap.String("tenant_id", tenantID.String()),
	)

	return &model.AuthResponse{
		User:   model.ToUserResponse(user),
		Tokens: tokens,
	}, nil
}

func (s *authService) RefreshTokens(ctx context.Context, rawRefreshToken string) (*model.TokenPair, error) {
	hash := hashToken(rawRefreshToken)

	rt, err := s.repo.GetRefreshToken(ctx, hash)
	if err != nil {
		return nil, fmt.Errorf("AuthService.Refresh: %w", err)
	}
	if rt == nil {
		return nil, &domainerrors.BusinessRuleError{Code: "INVALID_REFRESH_TOKEN", Message: "refresh token is invalid or expired"}
	}

	// Revoke old token (rotation)
	if err := s.repo.RevokeRefreshToken(ctx, hash); err != nil {
		return nil, fmt.Errorf("AuthService.Refresh revoke: %w", err)
	}

	user, err := s.repo.GetUserByID(ctx, rt.UserID)
	if err != nil || user == nil {
		return nil, &domainerrors.BusinessRuleError{Code: "USER_NOT_FOUND", Message: "user not found"}
	}

	tokens, err := s.generateAndSaveTokens(ctx, user)
	if err != nil {
		return nil, err
	}

	s.logger.Info("token_refreshed", zap.String("user_id", user.ID.String()))
	return tokens, nil
}

func (s *authService) Logout(ctx context.Context, rawRefreshToken string) error {
	hash := hashToken(rawRefreshToken)
	if err := s.repo.RevokeRefreshToken(ctx, hash); err != nil {
		return fmt.Errorf("AuthService.Logout: %w", err)
	}
	return nil
}

func (s *authService) ValidateToken(ctx context.Context, tokenStr string) (*model.JWTClaims, error) {
	return s.jwtSvc.ValidateAccessToken(tokenStr)
}

// ── helpers ───────────────────────────────────────────────────────────────────

func (s *authService) generateAndSaveTokens(ctx context.Context, user *model.UserCredential) (*model.TokenPair, error) {
	accessToken, expiresAt, err := s.jwtSvc.GenerateAccessToken(user)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	rawRefresh, refreshHash, err := s.jwtSvc.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	rt := &model.RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TenantID:  user.TenantID,
		TokenHash: refreshHash,
		ExpiresAt: time.Now().Add(s.refreshTTL),
		CreatedAt: time.Now(),
	}
	if err := s.repo.SaveRefreshToken(ctx, rt); err != nil {
		return nil, fmt.Errorf("save refresh token: %w", err)
	}

	return &model.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		ExpiresAt:    expiresAt,
		TokenType:    "Bearer",
	}, nil
}