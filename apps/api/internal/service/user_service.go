package service

import (
	"context"
	"fmt"
	"time"

	"github.com/yourusername/landing-cms/api/internal/domain"
	"github.com/yourusername/landing-cms/api/internal/util"
	"go.uber.org/zap"
)

type userService struct {
	userRepo   domain.UserRepository
	bcryptCost int
	logger     *zap.Logger
}

// NewUserService creates a new user service.
func NewUserService(
	userRepo domain.UserRepository,
	bcryptCost int,
	logger *zap.Logger,
) domain.UserService {
	return &userService{
		userRepo:   userRepo,
		bcryptCost: bcryptCost,
		logger:     logger,
	}
}

func (s *userService) GetByID(ctx context.Context, id string) (*domain.User, error) {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("userService.GetByID: %w", err)
	}
	return user, nil
}

func (s *userService) List(ctx context.Context, filter domain.UserFilter) ([]*domain.User, int, error) {
	users, total, err := s.userRepo.FindAll(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("userService.List: %w", err)
	}
	return users, total, nil
}

func (s *userService) Create(ctx context.Context, req *domain.CreateUserRequest) (*domain.User, error) {
	// Check email uniqueness
	existing, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("userService.Create: check email: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("email already in use")
	}

	// Hash password
	hash, err := util.HashPassword(req.Password, s.bcryptCost)
	if err != nil {
		return nil, fmt.Errorf("userService.Create: hash password: %w", err)
	}

	now := time.Now()
	user := &domain.User{
		ID:           util.NewID(),
		Email:        req.Email,
		PasswordHash: hash,
		Name:         req.Name,
		Role:         req.Role,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("userService.Create: %w", err)
	}

	s.logger.Info("user created", zap.String("user_id", user.ID), zap.String("email", user.Email))
	return user, nil
}

func (s *userService) Update(ctx context.Context, id string, req *domain.UpdateUserRequest) (*domain.User, error) {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("userService.Update: find user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}

	if req.Name != nil {
		user.Name = *req.Name
	}
	if req.Role != nil {
		user.Role = *req.Role
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	user.UpdatedAt = time.Now()

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("userService.Update: %w", err)
	}

	return user, nil
}

func (s *userService) ChangePassword(ctx context.Context, id string, req *domain.ChangePasswordRequest) error {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("userService.ChangePassword: find user: %w", err)
	}
	if user == nil {
		return fmt.Errorf("user not found")
	}

	// Verify current password
	if !util.CheckPassword(req.CurrentPassword, user.PasswordHash) {
		return fmt.Errorf("current password is incorrect")
	}

	// Hash new password
	hash, err := util.HashPassword(req.NewPassword, s.bcryptCost)
	if err != nil {
		return fmt.Errorf("userService.ChangePassword: hash password: %w", err)
	}

	user.PasswordHash = hash
	user.UpdatedAt = time.Now()

	if err := s.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("userService.ChangePassword: %w", err)
	}

	return nil
}

func (s *userService) Delete(ctx context.Context, id string) error {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("userService.Delete: find user: %w", err)
	}
	if user == nil {
		return fmt.Errorf("user not found")
	}

	if err := s.userRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("userService.Delete: %w", err)
	}

	s.logger.Info("user deleted", zap.String("user_id", id))
	return nil
}
