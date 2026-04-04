package service

import (
	"context"
	"fmt"
	"time"

	domainerrors "github.com/fashion-platform/shared/errors"
	"github.com/fashion-platform/user-service/internal/event"
	"github.com/fashion-platform/user-service/internal/model"
	"github.com/fashion-platform/user-service/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type UserService interface {
	GetOrCreateProfile(ctx context.Context, authID, tenantID uuid.UUID, email string) (*model.User, error)
	UpdateProfile(ctx context.Context, authID uuid.UUID, req *model.UpdateProfileRequest) (*model.User, error)
	CreateAddress(ctx context.Context, userID, tenantID uuid.UUID, req *model.CreateAddressRequest) (*model.Address, error)
	ListAddresses(ctx context.Context, userID uuid.UUID) ([]*model.Address, error)
	UpdateAddress(ctx context.Context, addressID, userID uuid.UUID, req *model.UpdateAddressRequest) (*model.Address, error)
	DeleteAddress(ctx context.Context, addressID, userID uuid.UUID) error
	SetDefaultAddress(ctx context.Context, addressID, userID uuid.UUID) error
}

type userService struct {
	repo     repository.UserRepository
	producer *event.Producer
	logger   *zap.Logger
}

func NewUserService(repo repository.UserRepository, producer *event.Producer, logger *zap.Logger) UserService {
	return &userService{repo: repo, producer: producer, logger: logger}
}

func (s *userService) GetOrCreateProfile(ctx context.Context, authID, tenantID uuid.UUID, email string) (*model.User, error) {
	user, err := s.repo.GetUserByAuthID(ctx, authID)
	if err != nil {
		return nil, fmt.Errorf("UserService.GetOrCreateProfile: %w", err)
	}
	if user != nil {
		return user, nil
	}

	// Auto-create profile on first access
	user = &model.User{
		ID:          uuid.New(),
		TenantID:    tenantID,
		AuthID:      authID,
		FirstName:   "User",
		LastName:    "",
		Preferences: []byte("{}"),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("UserService.GetOrCreateProfile create: %w", err)
	}
	return user, nil
}

func (s *userService) UpdateProfile(ctx context.Context, authID uuid.UUID, req *model.UpdateProfileRequest) (*model.User, error) {
	user, err := s.repo.GetUserByAuthID(ctx, authID)
	if err != nil {
		return nil, fmt.Errorf("UserService.UpdateProfile: %w", err)
	}
	if user == nil {
		return nil, &domainerrors.NotFoundError{Resource: "user", ID: authID.String()}
	}

	if req.FirstName != nil {
		user.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		user.LastName = *req.LastName
	}
	if req.Phone != nil {
		user.Phone = req.Phone
	}
	if req.Gender != nil {
		user.Gender = req.Gender
	}
	if req.AvatarURL != nil {
		user.AvatarURL = req.AvatarURL
	}
	user.UpdatedAt = time.Now()

	if err := s.repo.UpdateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("UserService.UpdateProfile update: %w", err)
	}

	// Publish Kafka event — non-blocking
	go func() {
		_ = s.producer.Publish(context.Background(), "user.profile.updated", event.UserProfileUpdatedEvent{
			EventType: "user.profile.updated",
			UserID:    user.ID.String(),
			TenantID:  user.TenantID.String(),
			Timestamp: time.Now(),
		})
	}()

	s.logger.Info("user_profile_updated", zap.String("user_id", user.ID.String()))
	return user, nil
}

func (s *userService) CreateAddress(ctx context.Context, userID, tenantID uuid.UUID, req *model.CreateAddressRequest) (*model.Address, error) {
	// Check address limit (max 5)
	existing, err := s.repo.ListAddresses(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("UserService.CreateAddress: %w", err)
	}
	if len(existing) >= 5 {
		return nil, &domainerrors.BusinessRuleError{
			Code:    "ADDRESS_LIMIT_EXCEEDED",
			Message: "maximum 5 addresses allowed per user",
		}
	}

	label := req.Label
	if label == "" {
		label = "home"
	}
	country := req.Country
	if country == "" {
		country = "India"
	}

	isDefault := len(existing) == 0 // first address is always default

	addr := &model.Address{
		ID:        uuid.New(),
		UserID:    userID,
		TenantID:  tenantID,
		Label:     label,
		Line1:     req.Line1,
		Line2:     req.Line2,
		City:      req.City,
		State:     req.State,
		Pincode:   req.Pincode,
		Country:   country,
		IsDefault: isDefault,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.CreateAddress(ctx, addr); err != nil {
		return nil, fmt.Errorf("UserService.CreateAddress: %w", err)
	}

	return addr, nil
}

func (s *userService) ListAddresses(ctx context.Context, userID uuid.UUID) ([]*model.Address, error) {
	return s.repo.ListAddresses(ctx, userID)
}

func (s *userService) UpdateAddress(ctx context.Context, addressID, userID uuid.UUID, req *model.UpdateAddressRequest) (*model.Address, error) {
	addr, err := s.repo.GetAddressByID(ctx, addressID, userID)
	if err != nil {
		return nil, fmt.Errorf("UserService.UpdateAddress: %w", err)
	}
	if addr == nil {
		return nil, &domainerrors.NotFoundError{Resource: "address", ID: addressID.String()}
	}

	if req.Label != nil {
		addr.Label = *req.Label
	}
	if req.Line1 != nil {
		addr.Line1 = *req.Line1
	}
	if req.Line2 != nil {
		addr.Line2 = req.Line2
	}
	if req.City != nil {
		addr.City = *req.City
	}
	if req.State != nil {
		addr.State = *req.State
	}
	if req.Pincode != nil {
		addr.Pincode = *req.Pincode
	}
	if req.Country != nil {
		addr.Country = *req.Country
	}
	addr.UpdatedAt = time.Now()

	if err := s.repo.UpdateAddress(ctx, addr); err != nil {
		return nil, fmt.Errorf("UserService.UpdateAddress: %w", err)
	}
	return addr, nil
}

func (s *userService) DeleteAddress(ctx context.Context, addressID, userID uuid.UUID) error {
	addr, err := s.repo.GetAddressByID(ctx, addressID, userID)
	if err != nil {
		return fmt.Errorf("UserService.DeleteAddress: %w", err)
	}
	if addr == nil {
		return &domainerrors.NotFoundError{Resource: "address", ID: addressID.String()}
	}
	return s.repo.DeleteAddress(ctx, addressID, userID)
}

func (s *userService) SetDefaultAddress(ctx context.Context, addressID, userID uuid.UUID) error {
	addr, err := s.repo.GetAddressByID(ctx, addressID, userID)
	if err != nil {
		return fmt.Errorf("UserService.SetDefaultAddress: %w", err)
	}
	if addr == nil {
		return &domainerrors.NotFoundError{Resource: "address", ID: addressID.String()}
	}

	// Clear existing default then set new one
	if err := s.repo.ClearDefaultAddress(ctx, userID); err != nil {
		return fmt.Errorf("UserService.SetDefaultAddress clear: %w", err)
	}
	return s.repo.SetDefaultAddress(ctx, addressID, userID)
}