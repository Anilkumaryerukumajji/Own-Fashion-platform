package service

import (
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/fashion-platform/auth-service/internal/model"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTService interface {
	GenerateAccessToken(user *model.UserCredential) (string, time.Time, error)
	GenerateRefreshToken() (raw string, hash string, err error)
	ValidateAccessToken(tokenStr string) (*model.JWTClaims, error)
}

type jwtService struct {
	secret    []byte
	accessTTL time.Duration
}

func NewJWTService(secret string, accessTTL time.Duration) JWTService {
	return &jwtService{
		secret:    []byte(secret),
		accessTTL: accessTTL,
	}
}

type jwtClaims struct {
	UserID   string `json:"user_id"`
	TenantID string `json:"tenant_id"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	JTI      string `json:"jti"`
	jwt.RegisteredClaims
}

func (s *jwtService) GenerateAccessToken(user *model.UserCredential) (string, time.Time, error) {
	expiresAt := time.Now().Add(s.accessTTL)
	claims := jwtClaims{
		UserID:   user.ID.String(),
		TenantID: user.TenantID.String(),
		Email:    user.Email,
		Role:     user.Role,
		JTI:      uuid.New().String(),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   user.ID.String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("JWTService.GenerateAccessToken: %w", err)
	}
	return signed, expiresAt, nil
}

func (s *jwtService) GenerateRefreshToken() (string, string, error) {
	raw := uuid.New().String() + uuid.New().String()
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(raw)))
	return raw, hash, nil
}

func (s *jwtService) ValidateAccessToken(tokenStr string) (*model.JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &jwtClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(*jwtClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	return &model.JWTClaims{
		UserID:   claims.UserID,
		TenantID: claims.TenantID,
		Email:    claims.Email,
		Role:     claims.Role,
		JTI:      claims.JTI,
	}, nil
}