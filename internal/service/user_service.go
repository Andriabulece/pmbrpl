package service

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/rpl/rpl-web/internal/model"
	"github.com/rpl/rpl-web/internal/repository"
	"github.com/rpl/rpl-web/internal/rbac"
	"github.com/rpl/rpl-web/internal/auth"
)

// UserService implements model.UserService
type UserService struct {
	repo      repository.UserRepository
	roleRepo  repository.RoleRepository
	authStore auth.SessionManager
}

// NewUserService creates a new UserService
func NewUserService(repo repository.UserRepository, roleRepo repository.RoleRepository, authStore auth.SessionManager) *UserService {
	return &UserService{
		repo:      repo,
		roleRepo:  roleRepo,
		authStore: authStore,
	}
}

// Create creates a new user
func (s *UserService) Create(cmd *model.UserCreate) (*model.UserResponse, error) {
	// Validate role code
	_, err := rbac.GetRole(cmd.RoleCode)
	if err != nil {
		return nil, fmt.Errorf("invalid role code: %w", err)
	}

	// Create user model
	user := &model.User{
		Username: cmd.Username,
		Email:    cmd.Email,
		Password: cmd.Password,
		RoleCode: cmd.RoleCode,
	}

	// Set password
	if err := user.SetPassword(cmd.Password); err != nil {
		return nil, fmt.Errorf("hashing password: %w", err)
	}

	// Create user in database
	if err := s.repo.Create(user); err != nil {
		return nil, fmt.Errorf("creating user: %w", err)
	}

	// Convert to response
	response := user.ToResponse()

	return &model.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Role:      user.RoleCode,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		IsActive:  user.IsActive,
	}, nil
}

// Update updates an existing user
func (s *UserService) Update(id string, cmd *model.UserUpdate) (*model.UserResponse, error) {
	// Get existing user
	user, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("getting user: %w", err)
	}

	// Apply updates
	if cmd.Username != nil {
		user.Username = *cmd.Username
	}
	if cmd.Email != nil {
		user.Email = *cmd.Email
	}
	if cmd.Password != nil {
		if err := user.SetPassword(*cmd.Password); err != nil {
			return nil, fmt.Errorf("hashing new password: %w", err)
		}
	}
	if cmd.RoleCode != nil {
		// Validate role code
		_, err := rbac.GetRole(*cmd.RoleCode)
		if err != nil {
			return nil, fmt.Errorf("invalid role code: %w", err)
		}
		user.RoleCode = *cmd.RoleCode
	}

	// Update in database
	if err := s.repo.Update(user); err != nil {
		return nil, fmt.Errorf("updating user: %w", err)
	}

	// Convert to response
	response := user.ToResponse()

	return &model.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Role:      user.RoleCode,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		IsActive:  user.IsActive,
	}, nil
}

// Delete deletes a user
func (s *UserService) Delete(id string) error {
	// Check if user can be deleted (superadmin cannot delete themselves via this method)
	// Get current user's role from session would be needed in real app

	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("deleting user: %w", err)
	}

	return nil
}

// SoftDelete soft-deletes a user
func (s *UserService) SoftDelete(id string) error {
	if err := s.repo.SoftDelete(id); err != nil {
		return fmt.Errorf("soft deleting user: %w", err)
	}

	return nil
}

// Get retrieves a user by ID
func (s *UserService) Get(id string) (*model.UserResponse, error) {
	user, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("getting user: %w", err)
	}

	return user.ToResponse(), nil
}

// GetByUsername retrieves a user by username
func (s *UserService) GetByUsername(username string) (*model.UserResponse, error) {
	user, err := s.repo.GetByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("getting user by username: %w", err)
	}

	return user.ToResponse(), nil
}

// List lists users with filtering
func (s *UserService) List(filter *model.UserFilter) ([]*model.UserResponse, error) {
	users, err := s.repo.Search(filter)
	if err != nil {
		return nil, fmt.Errorf("listing users: %w", err)
	}

	var responses []*model.UserResponse
	for _, u := range users {
		responses = append(responses, u.ToResponse())
	}

	return responses, nil
}

// Login authenticates a user and returns a token
func (s *UserService) Login(username, password string) (*model.LoginResponse, error) {
	// Get user by username
	user, err := s.repo.GetByUsername(username)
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

	// Create session
	if err := authStore.Create(nil, user.Username, user.RoleCode); err != nil {
		log.Printf("Warning: failed to create session: %v", err)
	}

	return &model.LoginResponse{
		Token: token,
		User:  user.ToResponse(),
	}, nil
}

// Logout logs out a user
func (s *UserService) Logout(userID string) error {
	// Invalidate session
	// This would typically call the session store to invalidate
	// For now, just log the logout
	log.Printf("User logged out: %s", userID)
	return nil
}

// ChangePassword changes a user's password
func (s *UserService) ChangePassword(userID, oldPassword, newPassword string) error {
	// Get user
	user, err := s.repo.GetByID(userID)
	if err != nil {
		return fmt.Errorf("getting user: %w", err)
	}

	// Verify old password
	if !user.CheckPassword(oldPassword) {
		return errors.New("old password is incorrect")
	}

	// Set new password
	if err := user.SetPassword(newPassword); err != nil {
		return fmt.Errorf("hashing new password: %w", err)
	}

	// Update user
	if err := s.repo.Update(user); err != nil {
		return fmt.Errorf("updating user with new password: %w", err)
	}

	return nil
}

// GetEffectiveRole returns the most specific role for a user
func (s *UserService) GetEffectiveRole(userID string) (string, error) {
	return rbac.GetEffectiveRole(s.repo.db, userID)
}

// HasPermission checks if a user has a specific permission
func (s *UserService) HasPermission(userID, permission string) (bool, error) {
	// Get user
	user, err := s.repo.GetByID(userID)
	if err != nil {
		return false, fmt.Errorf("getting user: %w", err)
	}

	// Get effective permissions
	registry := rbac.GetDefaultRoleRegistry()
	return user.HasPermission(permission, registry), nil
}

// HasAnyPermission checks if a user has any of the given permissions
func (s *UserService) HasAnyPermission(userID string, perms ...string) (bool, error) {
	user, err := s.repo.GetByID(userID)
	if err != nil {
		return false, fmt.Errorf("getting user: %w", err)
	}

	registry := rbac.GetDefaultRoleRegistry()
	return user.HasAnyPermission(perms, registry), nil
}

// HasAllPermissions checks if a user has all of the given permissions
func (s *UserService) HasAllPermissions(userID string, perms ...string) (bool, error) {
	user, err := s.repo.GetByID(userID)
	if err != nil {
		return false, fmt.Errorf("getting user: %w", err)
	}

	registry := rbac.GetDefaultRoleRegistry()
	return user.HasAllPermissions(perms, registry), nil
}
