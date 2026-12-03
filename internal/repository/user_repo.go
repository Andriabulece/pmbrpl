package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"log"

	"github.com/rpl/rpl-web/internal/model"
	"github.com/jmoiron/sqlx"
)

// UserRepository implements model.UserRepository
type UserRepository struct {
	db *sqlx.DB
}

// NewUserRepository creates a new UserRepository
func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create creates a new user
func (r *UserRepository) Create(user *model.User) error {
	if err := user.Validate(); err != nil {
		return fmt.Errorf("validating user: %w", err)
	}

	// Hash password
	if err := user.SetPassword(user.Password); err != nil {
		return fmt.Errorf("setting password: %w", err)
	}

	// Set defaults
	now := time.Now().UTC()
	user.CreatedAt = now
	user.UpdatedAt = now
	user.IsActive = true

	// Insert user
	_, err := r.db.Exec(
		"INSERT INTO users (username, email, password, role_code, created_at, updated_at, is_active) VALUES (?, ?, ?, ?, ?, ?, ?)",
		user.Username,
		user.Email,
		user.Password,
		user.RoleCode,
		user.CreatedAt,
		user.UpdatedAt,
		user.IsActive,
	)
	if err != nil {
		return fmt.Errorf("creating user: %w", err)
	}

	log.Printf("User created: %s", user.Username)
	return nil
}

// Update updates an existing user
func (r *UserRepository) Update(user *model.User) error {
	if err := user.Validate(); err != nil {
		return fmt.Errorf("validating user: %w", err)
	}

	user.UpdatedAt = time.Now().UTC()

	// If password is being updated, hash it
	if user.Password != "" {
		if err := user.SetPassword(user.Password); err != nil {
			return fmt.Errorf("hashing new password: %w", err)
		}
	}

	_, err := r.db.Exec(
		"UPDATE users SET username = ?, email = ?, password = ?, role_code = ?, updated_at = ? WHERE id = ?",
		user.Username,
		user.Email,
		user.Password,
		user.RoleCode,
		user.UpdatedAt,
		user.ID,
	)
	if err != nil {
		return fmt.Errorf("updating user: %w", err)
	}

	log.Printf("User updated: %s", user.Username)
	return nil
}

// Delete deletes a user permanently
func (r *UserRepository) Delete(id string) error {
	result, err := r.db.Exec("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("deleting user: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("user not found: %s", id)
	}

	log.Printf("User deleted: %s", id)
	return nil
}

// SoftDelete soft-deletes a user (sets is_active to false)
func (r *UserRepository) SoftDelete(id string) error {
	now := time.Now().UTC()
	_, err := r.db.Exec(
		"UPDATE users SET is_active = false, updated_at = ? WHERE id = ?",
		now, id,
	)
	if err != nil {
		return fmt.Errorf("soft deleting user: %w", err)
	}
	log.Printf("User soft-deleted: %s", id)
	return nil
}

// GetByID retrieves a user by ID
func (r *UserRepository) GetByID(id string) (*model.User, error) {
	var user model.User
	err := r.db.Get(&user, "SELECT id, username, email, password, role_code, created_at, updated_at, is_active, last_login_at FROM users WHERE id = ?", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("user not found: %s", id)
		}
		return nil, fmt.Errorf("querying user by ID: %w", err)
	}
	return &user, nil
}

// GetByUsername retrieves a user by username
func (r *UserRepository) GetByUsername(username string) (*model.User, error) {
	var user model.User
	err := r.db.Get(&user, "SELECT id, username, email, password, role_code, created_at, updated_at, is_active, last_login_at FROM users WHERE username = ?", username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("user not found: %s", username)
		}
		return nil, fmt.Errorf("querying user by username: %w", err)
	}
	return &user, nil
}

// Search searches for users matching the filter
func (r *UserRepository) Search(filter *model.UserFilter) ([]*model.User, error) {
	return model.Search(r.db, filter)
}

// Count counts users matching the filter
func (r *UserRepository) Count(filter *model.UserFilter) (int, error) {
	query := "SELECT COUNT(*) FROM users WHERE 1=1"
	args := []interface{}{}
	argIdx := 1

	if filter.Username != "" {
		query += fmt.Sprintf(" AND username LIKE ?", argIdx)
		args = append(args, "%"+filter.Username+"%")
		argIdx++
	}

	if filter.RoleCode != "" {
		query += fmt.Sprintf(" AND role_code = ?", argIdx)
		args = append(args, filter.RoleCode)
		argIdx++
	}

	if filter.IsActive != nil {
		query += fmt.Sprintf(" AND is_active = ?", argIdx)
		args = append(args, 1)
		argIdx++
	}

	var count int
	err := r.db.Get(&count, query, args...)
	if err != nil {
		return 0, fmt.Errorf("counting users: %w", err)
	}
	return count, nil
}

// TableName returns the database table name
func (r *UserRepository) TableName() string {
	return "users"
}
