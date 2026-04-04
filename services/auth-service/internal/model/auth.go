package model

import (
	"time"

	"github.com/google/uuid"
)

// ── DB models ────────────────────────────────────────────────────────────────

type UserCredential struct {
	ID             uuid.UUID  `json:"id"              db:"id"`
	TenantID       uuid.UUID  `json:"tenant_id"       db:"tenant_id"`
	Email          string     `json:"email"           db:"email"`
	PasswordHash   string     `json:"-"               db:"password_hash"`
	Role           string     `json:"role"            db:"role"`
	IsVerified     bool       `json:"is_verified"     db:"is_verified"`
	FailedAttempts int        `json:"failed_attempts" db:"failed_attempts"`
	LockedUntil    *time.Time `json:"locked_until"    db:"locked_until"`
	CreatedAt      time.Time  `json:"created_at"      db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"      db:"updated_at"`
	DeletedAt      *time.Time `json:"-"               db:"deleted_at"`
}

type RefreshToken struct {
	ID        uuid.UUID  `db:"id"`
	UserID    uuid.UUID  `db:"user_id"`
	TenantID  uuid.UUID  `db:"tenant_id"`
	TokenHash string     `db:"token_hash"`
	ExpiresAt time.Time  `db:"expires_at"`
	RevokedAt *time.Time `db:"revoked_at"`
	CreatedAt time.Time  `db:"created_at"`
}

// ── Request / Response ───────────────────────────────────────────────────────

type RegisterRequest struct {
	TenantID string `json:"tenant_id" binding:"required,uuid"`
	Email    string `json:"email"     binding:"required,email"`
	Password string `json:"password"  binding:"required,min=8"`
	Role     string `json:"role"      binding:"omitempty,oneof=customer manager tenant_admin"`
}

type LoginRequest struct {
	TenantID string `json:"tenant_id" binding:"required,uuid"`
	Email    string `json:"email"     binding:"required,email"`
	Password string `json:"password"  binding:"required"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type TokenPair struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	TokenType    string    `json:"token_type"`
}

type AuthResponse struct {
	User   *UserResponse `json:"user"`
	Tokens *TokenPair    `json:"tokens"`
}

type UserResponse struct {
	ID         uuid.UUID `json:"id"`
	TenantID   uuid.UUID `json:"tenant_id"`
	Email      string    `json:"email"`
	Role       string    `json:"role"`
	IsVerified bool      `json:"is_verified"`
}

func ToUserResponse(u *UserCredential) *UserResponse {
	return &UserResponse{
		ID:         u.ID,
		TenantID:   u.TenantID,
		Email:      u.Email,
		Role:       u.Role,
		IsVerified: u.IsVerified,
	}
}

// ── JWT Claims ───────────────────────────────────────────────────────────────

type JWTClaims struct {
	UserID   string `json:"user_id"`
	TenantID string `json:"tenant_id"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	JTI      string `json:"jti"`
}