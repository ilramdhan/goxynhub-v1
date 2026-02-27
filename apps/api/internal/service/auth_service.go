package service

import (
	"context"
	"fmt"
	"time"

	"github.com/yourusername/landing-cms/api/internal/domain"
	"github.com/yourusername/landing-cms/api/internal/util"
	"go.uber.org/zap"
)

type authService struct {
	userRepo         domain.UserRepository
	refreshTokenRepo domain.RefreshTokenRepository
	jwtManager       *util.JWTManager
	bcryptCost       int
	logger           *zap.Logger
}

// NewAuthService creates a new authentication service.
func NewAuthService(
	userRepo domain.UserRepository,
	refreshTokenRepo domain.RefreshTokenRepository,
	jwtManager *util.JWTManager,
	bcryptCost int,
	logger *zap.Logger,
) domain.AuthService {
	return &authService{
		userRepo:         userRepo,
		refreshTokenRepo: refreshTokenRepo,
		jwtManager:       jwtManager,
		bcryptCost:       bcryptCost,
		logger:           logger,
	}
}

func (s *authService) Login(ctx context.Context, req *domain.LoginRequest, userAgent, ipAddress string) (*domain.LoginResponse, string, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, "", fmt.Errorf("authService.Login: find user: %w", err)
	}

	// Generic error to prevent user enumeration
	if user == nil || !util.CheckPassword(req.Password, user.PasswordHash) {
		return nil, "", fmt.Errorf("invalid email or password")
	}

	if !user.IsActive {
		return nil, "", fmt.Errorf("account is disabled")
	}

	// Generate tokens
	accessToken, err := s.jwtManager.GenerateAccessToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, "", fmt.Errorf("authService.Login: generate access token: %w", err)
	}

	refreshToken, err := s.jwtManager.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, "", fmt.Errorf("authService.Login: generate refresh token: %w", err)
	}

	// Store refresh token hash
	tokenHash := util.HashToken(refreshToken)
	rt := &domain.RefreshToken{
		ID:        util.NewID(),
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(s.jwtManager.AccessExpiry() * 672), // 7 days
		CreatedAt: time.Now(),
		UserAgent: userAgent,
		IPAddress: ipAddress,
	}

	if err := s.refreshTokenRepo.Create(ctx, rt); err != nil {
		return nil, "", fmt.Errorf("authService.Login: store refresh token: %w", err)
	}

	// Update last login
	now := time.Now()
	user.LastLoginAt = &now
	user.UpdatedAt = now
	if err := s.userRepo.Update(ctx, user); err != nil {
		s.logger.Warn("failed to update last login", zap.String("user_id", user.ID), zap.Error(err))
	}

	s.logger.Info("user logged in",
		zap.String("user_id", user.ID),
		zap.String("email", user.Email),
		zap.String("ip", ipAddress),
	)

	return &domain.LoginResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int64(s.jwtManager.AccessExpiry().Seconds()),
		User:        user,
	}, refreshToken, nil
}

func (s *authService) RefreshToken(ctx context.Context, refreshToken string, userAgent, ipAddress string) (*domain.LoginResponse, string, error) {
	// Validate refresh token JWT
	userID, err := s.jwtManager.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, "", fmt.Errorf("invalid refresh token")
	}

	// Check token in DB
	tokenHash := util.HashToken(refreshToken)
	storedToken, err := s.refreshTokenRepo.FindByHash(ctx, tokenHash)
	if err != nil {
		return nil, "", fmt.Errorf("authService.RefreshToken: find token: %w", err)
	}

	if storedToken == nil {
		return nil, "", fmt.Errorf("refresh token not found or revoked")
	}

	if storedToken.UserID != userID {
		return nil, "", fmt.Errorf("token user mismatch")
	}

	// Revoke old token (token rotation)
	if err := s.refreshTokenRepo.RevokeByID(ctx, storedToken.ID); err != nil {
		return nil, "", fmt.Errorf("authService.RefreshToken: revoke old token: %w", err)
	}

	// Get user
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil || user == nil {
		return nil, "", fmt.Errorf("user not found")
	}

	if !user.IsActive {
		return nil, "", fmt.Errorf("account is disabled")
	}

	// Generate new tokens
	accessToken, err := s.jwtManager.GenerateAccessToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, "", fmt.Errorf("authService.RefreshToken: generate access token: %w", err)
	}

	newRefreshToken, err := s.jwtManager.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, "", fmt.Errorf("authService.RefreshToken: generate refresh token: %w", err)
	}

	// Store new refresh token
	newTokenHash := util.HashToken(newRefreshToken)
	rt := &domain.RefreshToken{
		ID:        util.NewID(),
		UserID:    user.ID,
		TokenHash: newTokenHash,
		ExpiresAt: time.Now().Add(s.jwtManager.AccessExpiry() * 672),
		CreatedAt: time.Now(),
		UserAgent: userAgent,
		IPAddress: ipAddress,
	}

	if err := s.refreshTokenRepo.Create(ctx, rt); err != nil {
		return nil, "", fmt.Errorf("authService.RefreshToken: store new token: %w", err)
	}

	return &domain.LoginResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int64(s.jwtManager.AccessExpiry().Seconds()),
		User:        user,
	}, newRefreshToken, nil
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	tokenHash := util.HashToken(refreshToken)
	storedToken, err := s.refreshTokenRepo.FindByHash(ctx, tokenHash)
	if err != nil {
		return fmt.Errorf("authService.Logout: find token: %w", err)
	}

	if storedToken == nil {
		return nil // Already revoked or not found — treat as success
	}

	if err := s.refreshTokenRepo.RevokeByID(ctx, storedToken.ID); err != nil {
		return fmt.Errorf("authService.Logout: revoke token: %w", err)
	}

	return nil
}

func (s *authService) GetCurrentUser(ctx context.Context, userID string) (*domain.User, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("authService.GetCurrentUser: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}
	return user, nil
}
