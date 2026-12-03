package model

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/go-jwt/v5"
	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"
)

// User represents the application user
type User struct {
	ID          string    `db:"id" json:"id"`
	Username    string    `db:"username" json:"username"`
	Email       string    `db:"email" json:"email"`
	Password    string    `db:"password" json:"-"` // Never expose in JSON
	RoleCode    string    `db:"role_code" json:"role"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
	IsActive    bool      `db:"is_active" json:"is_active"`
	LastLoginAt sql.NullTime `db:"last_login_at" json:"last_login_at,omitempty"`
}

// UserCreate represents the data needed to create a user
type UserCreate struct {
	Username string `json:"username" validate:"required,min=3,max=50"`
	Email    string `json:"email" validate:"required,email,max=100"`
	Password string `json:"password" validate:"required,min=8"`
	RoleCode string `json:"role_code" validate:"required,oneof=superadmin admin dosen mahasiswa"`
}

// UserUpdate represents the data needed to update a user
type UserUpdate struct {
	Username *string `json:"username" validate:"omitempty,min=3,max=50"`
	Email    *string `json:"email" validate:"omitempty,email,max=100"`
	Password *string `json:"password" validate:"omitempty,min=8"`
	RoleCode *string `json:"role_code" validate:"omitempty,oneof=superadmin admin dosen mahasiswa"`
}

// UserResponse represents the response data for a user
type UserResponse struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	Email       string    `json:"email"`
	Role        string    `json:"role"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	IsActive    bool      `json:"is_active"`
	LastLoginAt *string   `json:"last_login_at,omitempty"`
}

// ToResponse converts a User to UserResponse
func (u *User) ToResponse() UserResponse {
	lastLogin := ""
	if u.LastLoginAt.Valid {
		lastLogin = u.LastLoginAt.Time.Format("2006-01-02 15:04:05")
	}

	return UserResponse{
		ID:          u.ID,
		Username:    u.Username,
		Email:       u.Email,
		Role:        u.RoleCode,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
		IsActive:    u.IsActive,
		LastLoginAt: &lastLogin,
	}
}

// Validate validates user data
func (u *User) Validate() error {
	if u.Username == "" {
		return errors.New("username is required")
	}
	if strings.TrimSpace(u.Username) == "" {
		return errors.New("username cannot be empty")
	}
	if len(u.Username) < 3 {
		return errors.New("username must be at least 3 characters")
	}
	if len(u.Username) > 50 {
		return errors.New("username must be at most 50 characters")
	}

	if u.Email == "" {
		return errors.New("email is required")
	}
	if !strings.Contains(u.Email, "@") {
		return errors.New("invalid email format")
	}

	if u.Password != "" && len(u.Password) < 8 {
		return errors.New("password must be at least 8 characters")
	}

	if u.RoleCode == "" {
		return errors.New("role code is required")
	}

	return nil
}

// SetPassword sets the password hash
func (u *User) SetPassword(password string) error {
	hashed, err := bcrypt.HashPassword(password)
	if err != nil {
		return fmt.Errorf("hashing password: %w", err)
	}
	u.Password = hashed
	return nil
}

// CheckPassword verifies a password against the user's hash
func (u *User) CheckPassword(password string) bool {
	return auth.CheckPassword(password, u.Password)
}

// FromDBRow creates a User from a database row
func FromDBRow(row *sqlx.Row) (*User, error) {
	var u User
	var lastLogin sql.NullTime

	err := row.Scan(
		&u.ID,
		&u.Username,
		&u.Email,
		&u.Password,
		&u.RoleCode,
		&u.CreatedAt,
		&u.UpdatedAt,
		&u.IsActive,
		&lastLogin,
	)
	if err != nil {
		return nil, fmt.Errorf("scanning user row: %w", err)
	}

	u.LastLoginAt = lastLogin
	return &u, nil
}

// FromDBRows creates Users from multiple database rows
func FromDBRows(rows *sqlx.Rows) ([]*User, error) {
	var users []*User
	for rows.Next() {
		var u User
		var lastLogin sql.NullTime

		err := rows.Scan(
			&u.ID,
			&u.Username,
			&u.Email,
			&u.Password,
			&u.RoleCode,
			&u.CreatedAt,
			&u.UpdatedAt,
			&u.IsActive,
			&lastLogin,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning user row: %w", err)
		}

		u.LastLoginAt = lastLogin
		users = append(users, &u)
	}
	return users, rows.Err()
}

// GenerateJWT generates a JWT token for the user
func (u *User) GenerateJWT(secret string) (string, error) {
	claims := jwt.MapClaims{
		"sub": u.ID,
		"uid": u.Username,
		"role": u.RoleCode,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
		"iat": time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ParseJWT parses a JWT token and returns the claims
func ParseJWT(tokenString, secret string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Method)
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, fmt.Errorf("parsing JWT: %w", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid JWT token")
}

// ValidateJWT validates a JWT token
func ValidateJWT(tokenString, secret string) (bool, jwt.MapClaims) {
	claims, err := ParseJWT(tokenString, secret)
	if err != nil {
		return false, nil
	}
	return true, claims
}

// UserFilter filters users based on criteria
type UserFilter struct {
	Username string
	RoleCode string
	IsActive *bool
}

// Search searches for users matching the filter
func Search(db *sqlx.DB, filter *UserFilter) ([]*User, error) {
	query := "SELECT id, username, email, role_code, created_at, updated_at, is_active, last_login_at FROM users WHERE 1=1"
	args := []interface{}{}
	argIdx := 1

	if filter.Username != "" {
		query += fmt.Sprintf(" AND username LIKE %s", argIdx)
		args = append(args, "%"+filter.Username+"%")
		argIdx++
	}

	if filter.RoleCode != "" {
		query += fmt.Sprintf(" AND role_code = %s", argIdx)
		args = append(args, filter.RoleCode)
		argIdx++
	}

	if filter.IsActive != nil {
		if *filter.IsActive {
			query += fmt.Sprintf(" AND is_active = %s", argIdx)
		} else {
			query += fmt.Sprintf(" AND is_active = %s", argIdx)
		}
		args = append(args, 1)
		argIdx++
	}

	query += " ORDER BY created_at DESC"

	var users []*User
	err := db.Select(&users, query, args...)
	if err != nil {
		return nil, fmt.Errorf("searching users: %w", err)
	}

	return users, nil
}

// GetByUsername retrieves a user by username
func GetByUsername(db *sqlx.DB, username string) (*User, error) {
	var user User
	err := db.Get(&user, "SELECT id, username, email, password, role_code, created_at, updated_at, is_active, last_login_at FROM users WHERE username = ?", username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("user not found: %s", username)
		}
		return nil, fmt.Errorf("querying user by username: %w", err)
	}
	return &user, nil
}

// GetByID retrieves a user by ID
func GetByID(db *sqlx.DB, id string) (*User, error) {
	var user User
	err := db.Get(&user, "SELECT id, username, email, password, role_code, created_at, updated_at, is_active, last_login_at FROM users WHERE id = ?", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("user not found: %s", id)
		}
		return nil, fmt.Errorf("querying user by ID: %w", err)
	}
	return &user, nil
}

// Create creates a new user
func Create(db *sqlx.DB, user *User) error {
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
	_, err := db.Exec(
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

	return nil
}

// Update updates an existing user
func Update(db *sqlx.DB, user *User) error {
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

	_, err := db.Exec(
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

	return nil
}

// Delete deletes a user
func Delete(db *sqlx.DB, id string) error {
	result, err := db.Exec("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("deleting user: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("user not found: %s", id)
	}

	return nil
}

// SoftDelete soft-deletes a user (sets is_active to false)
func SoftDelete(db *sqlx.DB, id string) error {
	now := time.Now().UTC()
	_, err := db.Exec(
		"UPDATE users SET is_active = false, updated_at = ? WHERE id = ?",
		now, id,
	)
	if err != nil {
		return fmt.Errorf("soft deleting user: %w", err)
	}
	return nil
}

// TableName returns the database table name
func (u *User) TableName() string {
	return "users"
}

// Permissions returns the effective permissions for the user's role
func (u *User) Permissions(registry *rbac.RoleRegistry) ([]string, error) {
	return u.Role.GetEffectivePermissions(registry)
}

// HasPermission checks if the user has a specific permission
func (u *User) HasPermission(perm string, registry *rbac.RoleRegistry) bool {
	perms, err := u.Permissions(registry)
	if err != nil {
		return false
	}
	for _, p := range perms {
		if p == perm {
			return true
		}
	}
	return false
}

// HasAnyPermission checks if the user has any of the given permissions
func (u *User) HasAnyPermission(perms []string, registry *rbac.RoleRegistry) bool {
	permsFromRole, err := u.Permissions(registry)
	if err != nil {
		return false
	}
	for _, p := range perms {
		for _, rp := range permsFromRole {
			if rp == p || rp == "*:*" {
				return true
			}
		}
	}
	return false
}

// HasAllPermissions checks if the user has all of the given permissions
func (u *User) HasAllPermissions(perms []string, registry *rbac.RoleRegistry) bool {
	permsFromRole, err := u.Permissions(registry)
	if err != nil {
		return false
	}
	for _, p := range perms {
		found := false
		for _, rp := range permsFromRole {
			if rp == p || rp == "*:*" {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// Role returns the role model for the user
func (u *User) Role() *Role {
	return rbac.NewRoleConcrete(u.RoleCode, getRoleName(u.RoleCode))
}

func getRoleName(code string) string {
	names := map[string]string{
		"superadmin": "Super Admin",
		"admin":      "Admin",
		"dekan":      "Dekan",
		"wakildekan": "Wakil Dekan",
		"kabag_tu":   "Kabag TU",
		"keuangan":   "Keuangan",
		"ketuaprodi": "Ketua Program Studi",
		"staftprodi": "Staf Program Studi",
		"dosen":      "Dosen",
		"mahasiswa":  "Mahasiswa",
	}
	if name, ok := names[code]; ok {
		return name
	}
	return "Unknown"
}

// UserRepository defines the interface for user data operations
type UserRepository interface {
	Create(*User) error
	Update(*User) error
	Delete(string) error
	SoftDelete(string) error
	GetByID(string) (*User, error)
	GetByUsername(string) (*User, error)
	Search(*UserFilter) ([]*User, error)
	Count(*UserFilter) (int, error)
}

// UserService defines the service layer for user operations
type UserService interface {
	Create(*UserCreate) (*UserResponse, error)
	Update(id string, *UserUpdate) (*UserResponse, error)
	Delete(id string) error
	SoftDelete(id string) error
	Get(id string) (*UserResponse, error)
	GetByUsername(string) (*UserResponse, error)
	List(*UserFilter) ([]*UserResponse, error)
	Login(username, password string) (*LoginResponse, error)
	Logout(string) error
}

// LoginResponse represents the login response
type LoginResponse struct {
	Token string `json:"token"`
	User  *UserResponse `json:"user"`
}

// TokenDetails contains JWT token details
type TokenDetails struct {
	Token string `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	RefreshAfter time.Time `json:"refresh_after"`
}

// RefreshTokenRequest represents a refresh token request
type RefreshTokenRequest struct {
	Token string `json:"token" validate:"required"`
}

// RefreshTokenResponse represents a refresh token response
type RefreshTokenResponse struct {
	Token string `json:"token"`
	User  *UserResponse `json:"user"`
}

// ChangePasswordRequest represents a change password request
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}

// ChangePasswordResponse represents a change password response
type ChangePasswordResponse struct {
	Success bool `json:"success"`
}

// UserActivity represents user activity tracking
type UserActivity struct {
	ID        string    `db:"id" json:"id"`
	UserID    string    `db:"user_id" json:"user_id"`
	Action    string    `db:"action" json:"action"`
	IPAddress string    `db:"ip_address" json:"-"`
	UserAgent string    `db:"user_agent" json:"-"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

// TableName for user activity
func (u *UserActivity) TableName() string {
	return "user_activities"
}

// CreateActivity creates a user activity record
func CreateActivity(db *sqlx.DB, userID, action, ipAddress, userAgent string) error {
	now := time.Now().UTC()
	_, err := db.Exec(
		"INSERT INTO user_activities (user_id, action, ip_address, user_agent, created_at) VALUES (?, ?, ?, ?, ?)",
		userID, action, ipAddress, userAgent, now,
	)
	return err
}

// GetUserActivities retrieves user activity history
func GetUserActivities(db *sqlx.DB, userID string, limit int) ([]*UserActivity, error) {
	var activities []*UserActivity
	query := "SELECT id, user_id, action, ip_address, user_agent, created_at FROM user_activities WHERE user_id = ? ORDER BY created_at DESC"
	if limit > 0 {
		query += " LIMIT ?"
		err := db.Select(&activities, query, userID, limit)
		return activities, err
	}
	err := db.Select(&activities, query, userID)
	return activities, err
}
