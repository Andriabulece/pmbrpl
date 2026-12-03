package service

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/rpl/rpl-web/internal/model"
	"github.com/rpl/rpl-web/internal/repository"
	"github.com/rpl/rpl-web/internal/database"
)

// AuthService handles authentication-related operations
type AuthService struct {
	userRepo repository.UserRepository
	db       *database.DB
}

// NewAuthService creates a new AuthService
func NewAuthService(userRepo repository.UserRepository, db *database.DB) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		db:       db,
	}
}

// LoginWithSession authenticates a user and creates a session
func (s *AuthService) LoginWithSession(username, password string) (*model.LoginResponse, error) {
	// Get user by username
	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("authenticating user: %w", err)
	}

	// Check if user is active
	if !user.IsActive {
		return nil, errors.New("account is disabled")
	}

	// Check password
	if !user.CheckPassword(password) {
		return nil, errors.New("invalid password")
	}

	// Generate JWT token
	secret := "your-secret-key" // In production, get from config
	token, err := user.GenerateJWT(secret)
	if err != nil {
		return nil, fmt.Errorf("generating token: %w", err)
	}

	// Create session in database
	sessionErr := database.CreateSession(s.db, user.ID, username, user.RoleCode)
	if sessionErr != nil {
		log.Printf("Warning: failed to create session: %v", sessionErr)
	}

	return &model.LoginResponse{
		Token: token,
		User:  user.ToResponse(),
	}, nil
}

// RefreshToken refreshes an authentication token
func (s *AuthService) RefreshToken(token string) (*model.RefreshTokenResponse, error) {
	// Parse the current token
	valid, claims := model.ValidateJWT(token, "your-secret-key")
	if !valid {
		return nil, errors.New("invalid or expired token")
	}

	username, ok := claims["uid"].(string)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	userID, ok := claims["sub"].(string)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	// Get the user
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("getting user: %w", err)
	}

	// Generate new token
	secret := "your-secret-key"
	newToken, err := user.GenerateJWT(secret)
	if err != nil {
		return nil, fmt.Errorf("generating new token: %w", err)
	}

	return &model.RefreshTokenResponse{
		Token: newToken,
		User:  user.ToResponse(),
	}, nil
}

// LogoutWithSession logs out a user and invalidates their session
func (s *AuthService) LogoutWithSession(userID string) error {
	// Invalidate session in database
	err := database.InvalidateSession(s.db, userID)
	if err != nil {
		return fmt.Errorf("invalidating session: %w", err)
	}

	log.Printf("User logged out: %s", userID)
	return nil
}

// ValidateToken validates a JWT token and returns the claims
func (s *AuthService) ValidateToken(token string) (jwt.MapClaims, error) {
	valid, claims := model.ValidateJWT(token, "your-secret-key")
	if !valid {
		return nil, errors.New("invalid or expired token")
	}
	return claims, nil
}

// GetCurrentUser gets the current user from token
func (s *AuthService) GetCurrentUser(token string) (*model.UserResponse, error) {
	claims, err := s.ValidateToken(token)
	if err != nil {
		return nil, fmt.Errorf("validating token: %w", err)
	}

	userID, ok := claims["sub"].(string)
	if !ok {
		return nil, errors.New("invalid token claims: missing subject")
	}

	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("getting user: %w", err)
	}

	return user.ToResponse(), nil
}

// PasswordResetRequest initiates a password reset
func (s *AuthService) PasswordResetRequest(email string) error {
	// Find user by email
	user, err := s.userRepo.GetByUsername("") // Would need email search
	if err != nil {
		return fmt.Errorf("finding user: %w", err)
	}

	// In a real implementation, would send reset email
	log.Printf("Password reset requested for: %s", email)
	return nil
}

// ChangePassword changes a user's password (admin function)
func (s *AuthService) ChangePasswordAdmin(userID, newPassword string) error {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return fmt.Errorf("getting user: %w", err)
	}

	if err := user.SetPassword(newPassword); err != nil {
		return fmt.Errorf("hashing new password: %w", err)
	}

	if err := s.userRepo.Update(user); err != nil {
		return fmt.Errorf("updating user password: %w", err)
	}

	return nil
}

// GetUserPermissions gets all effective permissions for a user
func (s *AuthService) GetUserPermissions(userID string) ([]string, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("getting user: %w", err)
	}

	registry := rbac.GetDefaultRoleRegistry()
	return user.Permissions(registry)
}

// CheckUserPermission checks if a user has a specific permission
func (s *AuthService) CheckUserPermission(userID, permission string) (bool, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return false, fmt.Errorf("getting user: %w", err)
	}

	registry := rbac.GetDefaultRoleRegistry()
	return user.HasPermission(permission, registry), nil
}

// GetUserRole gets the effective role for a user
func (s *AuthService) GetUserRole(userID string) (string, error) {
	return rbac.GetEffectiveRole(s.userRepo.db, userID)
}

// SeedDefaultData seeds default data into the database
func (s *AuthService) SeedDefaultData() error {
	// Seed roles
	err := repository.SeedRoles(s.userRepo.db)
	if err != nil {
		return fmt.Errorf("seeding roles: %w", err)
	}

	// Seed program-specific roles
	err = repository.SeedProgramRoles(s.userRepo.db)
	if err != nil {
		return fmt.Errorf("seeding program roles: %w", err)
	}

	log.Println("Default data seeded successfully")
	return nil
}
