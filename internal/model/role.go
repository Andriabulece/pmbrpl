package model

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/rpl/rpl-web/internal/rbac"
)

// Role represents a role in the system
type Role struct {
	ID        string    `db:"id" json:"id"`
	Code      string    `db:"code" json:"code"`
	Name      string    `db:"name" json:"name"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

// RoleCreate represents the data needed to create a role
type RoleCreate struct {
	Code  string `json:"code" validate:"required,alpha"`
	Name  string `json:"name" validate:"required,min=3,max=50"`
	Roles []string `json:"roles,omitempty"` // Parent roles for hierarchy
}

// RoleUpdate represents the data needed to update a role
type RoleUpdate struct {
	Name  *string `json:"name" validate:"omitempty,min=3,max=50"`
	Roles *string `json:"roles,omitempty"` // Parent roles for hierarchy
}

// RoleResponse represents the response data for a role
type RoleResponse struct {
	ID        string    `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Parent    *string   `json:"parent,omitempty"`
	Children  []*string `json:"children,omitempty"`
}

// ToResponse converts a Role to RoleResponse
func (r *Role) ToResponse() RoleResponse {
	children := make([]*string, 0)
	if r.Children != nil {
		for _, c := range r.Children {
			cp := c
			children = append(children, &cp)
		}
	}

	parent := ""
	if r.Parent != nil {
		parent = *r.Parent
	}

	return RoleResponse{
		ID:        r.ID,
		Code:      r.Code,
		Name:      r.Name,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
		Parent:    &parent,
		Children:  children,
	}
}

// Validate validates role data
func (r *Role) Validate() error {
	if r.Code == "" {
		return errors.New("role code is required")
	}
	if strings.TrimSpace(r.Code) == "" {
		return errors.New("role code cannot be empty")
	}
	if len(r.Code) < 3 {
		return errors.New("role code must be at least 3 characters")
	}
	if len(r.Code) > 30 {
		return errors.New("role code must be at most 30 characters")
	}
	if !strings.ToLower(r.Code) == r.Code {
		return errors.New("role code must be lowercase")
	}

	if r.Name == "" {
		return errors.New("role name is required")
	}
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("role name cannot be empty")
	}

	return nil
}

// FromDBRow creates a Role from a database row
func FromDBRow(row *sqlx.Row) (*Role, error) {
	var r Role
	var parentSQL sql.NullString

	err := row.Scan(
		&r.ID,
		&r.Code,
		&r.Name,
		&r.CreatedAt,
		&r.UpdatedAt,
		&parentSQL,
	)
	if err != nil {
		return nil, fmt.Errorf("scanning role row: %w", err)
	}

	if parentSQL.Valid {
		r.Parent = &parentSQL.String
	}
	return &r, nil
}

// FromDBRows creates Roles from multiple database rows
func FromDBRows(rows *sqlx.Rows) ([]*Role, error) {
	var roles []*Role
	for rows.Next() {
		var r Role
		var parentSQL sql.NullString

		err := rows.Scan(
			&r.ID,
			&r.Code,
			&r.Name,
			&r.CreatedAt,
			&r.UpdatedAt,
			&parentSQL,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning role row: %w", err)
		}

		if parentSQL.Valid {
			r.Parent = &parentSQL.String
		}
		roles = append(roles, &r)
	}
	return roles, rows.Err()
}

// GetRoleName returns the display name for a role code
func GetRoleName(code string) string {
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
		"IP":         "Informatika",
		"HI":         "Sistem Informasi",
		"MIP":        "Magister Informatika",
		"MHI":        "Magister Sistem Informasi",
		"S3IP":       "Doktor Informatika",
	}
	if name, ok := names[code]; ok {
		return name
	}
	return code
}

// GetAllRoleCodes returns all role codes in the hierarchy
func GetAllRoleCodes() []string {
	return []string{
		"superadmin",
		"admin",
		"dekan",
		"wakildekan",
		"kabag_tu",
		"keuangan",
		"ketuaprodi",
		"staftprodi",
		"dosen",
		"mahasiswa",
		"ketuaprodi_IP",
		"ketuaprodi_HI",
		"ketuaprodi_MIP",
		"ketuaprodi_MHI",
		"ketuaprodi_S3IP",
		"staftprodi_IP",
		"staftprodi_HI",
		"staftprodi_MIP",
		"staftprodi_MHI",
		"staftprodi_S3IP",
		"dosen_IP",
		"dosen_HI",
		"dosen_MIP",
		"dosen_MHI",
		"dosen_S3IP",
		"mahasiswa_IP",
		"mahasiswa_HI",
		"mahasiswa_MIP",
		"mahasiswa_MHI",
		"mahasiswa_S3IP",
	}
}

// GetProgramRoleCodes returns role codes for a specific program
func GetProgramRoleCodes(programCode string) []string {
	codes := []string{
		fmt.Sprintf("ketuaprodi_%s", programCode),
		fmt.Sprintf("staftprodi_%s", programCode),
		fmt.Sprintf("dosen_%s", programCode),
		fmt.Sprintf("mahasiswa_%s", programCode),
	}
	return codes
}

// GetHierarchyPath returns the hierarchy path from a role to root
func GetHierarchyPath(code string) []string {
	codes := []string{}
	switch code {
	case "superadmin":
		codes = []string{"superadmin"}
	case "admin":
		codes = []string{"superadmin", "admin"}
	case "dekan":
		codes = []string{"superadmin", "admin", "dekan"}
	case "wakildekan":
		codes = []string{"superadmin", "admin", "wakildekan"}
	case "kabag_tu":
		codes = []string{"superadmin", "admin", "kabag_tu"}
	case "keuangan":
		codes = []string{"superadmin", "admin", "keuangan"}
	case "ketuaprodi":
		codes = []string{"superadmin", "admin", "ketua_prodi"}
	case "staftprodi":
		codes = []string{"superadmin", "admin", "staf_prodi"}
	case "dosen":
		codes = []string{"superadmin", "admin", "dosen"}
	case "mahasiswa":
		codes = []string{"superadmin", "admin", "mahasiswa"}
	default:
		// Check if it's a program-specific role
		if strings.HasPrefix(code, "ketuaprodi_") {
			codes = []string{"superadmin", "admin", "ketua_prodi", code}
		} else if strings.HasPrefix(code, "staftprodi_") {
			codes = []string{"superadmin", "admin", "staf_prodi", code}
		} else if strings.HasPrefix(code, "dosen_") {
			codes = []string{"superadmin", "admin", "dosen", code}
		} else if strings.HasPrefix(code, "mahasiswa_") {
			codes = []string{"superadmin", "admin", "mahasiswa", code}
		}
	}
	return codes
}

// GetParentRole returns the parent role code
func GetParentRole(code string) string {
	path := GetHierarchyPath(code)
	if len(path) >= 2 {
		return path[len(path)-2]
	}
	return ""
}

// GetLevel returns the hierarchical level of a role
func GetLevel(code string) int {
	switch code {
	case "superadmin":
		return 0
	case "admin":
		return 1
	case "dekan", "wakildekan", "kabag_tu", "keuangan":
		return 2
	case "ketuaprodi", "staftprodi", "dosen":
		return 3
	case "mahasiswa":
		return 4
	default:
		if strings.HasPrefix(code, "ketuaprodi_") ||
			strings.HasPrefix(code, "staftprodi_") ||
			strings.HasPrefix(code, "dosen_") ||
			strings.HasPrefix(code, "mahasiswa_") {
			return 3 // Program-specific roles
		}
		return 99 // Unknown
	}
}

// CanRoleAccess checks if a role can access another role's level
func CanRoleAccess(role, target string) bool {
	roleLevel := GetLevel(role)
	targetLevel := GetLevel(target)
	return roleLevel <= targetLevel
}

// GetSiblings returns sibling role codes (same parent)
func GetSiblings(code string) []string {
	path := GetHierarchyPath(code)
	if len(path) < 2 {
		return nil
	}
	parent := path[len(path)-2]
	// Return all roles with the same parent
	var siblings []string
	allCodes := GetAllRoleCodes()
	for _, c := range allCodes {
		if GetParentRole(c) == parent && c != code {
			siblings = append(siblings, c)
		}
	}
	return siblings
}

// GetCousins returns cousin role codes
func GetCousins(code string) []string {
	siblings := GetSiblings(code)
	var cousins []string
	for _, sibling := range siblings {
		cousins = append(cousins, GetSiblings(sibling)...)
	}
	// Remove duplicates
	seen := make(map[string]bool)
	var unique []string
	for _, c := range cousins {
		if !seen[c] {
			seen[c] = true
			unique = append(unique, c)
		}
	}
	return unique
}

// RoleRepository defines the interface for role data operations
type RoleRepository interface {
	Create(*Role) error
	Update(*Role) error
	Delete(string) error
	GetByCode(string) (*Role, error)
	GetAll() ([]*Role, error)
	GetByHierarchyLevel(int) ([]*Role, error)
}

// RoleService defines the service layer for role operations
type RoleService interface {
	Create(*RoleCreate) (*RoleResponse, error)
	Update(code string, *RoleUpdate) (*RoleResponse, error)
	Delete(code string) error
	Get(code string) (*RoleResponse, error)
	GetAll() ([]*RoleResponse, error)
	GetByLevel(int) ([]*RoleResponse, error)
	GetProgramRoles(programCode string) ([]*RoleResponse, error)
}

// Permission represents a permission in the system
type Permission struct {
	ID        string    `db:"id" json:"id"`
	Code      string    `db:"code" json:"code"`
	Name      string    `db:"name" json:"name"`
	Action    string    `db:"action" json:"action"`
	Resource  string    `db:"resource" json:"resource"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

// PermissionCreate represents the data needed to create a permission
type PermissionCreate struct {
	Code  string `json:"code" validate:"required,alpha"`
	Name  string `json:"name" validate:"required,min=3,max=50"`
	Action string `json:"action" validate:"required,alpha"`
	Resource string `json:"resource" validate:"required,alpha"`
}

// PermissionUpdate represents the data needed to update a permission
type PermissionUpdate struct {
	Name  *string `json:"name" validate:"omitempty,min=3,max=50"`
	Action *string `json:"action" validate:"omitempty,alpha"`
	Resource *string `json:"resource" validate:"omitempty,alpha"`
}

// PermissionResponse represents the response data for a permission
type PermissionResponse struct {
	ID        string    `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Action    string    `json:"action"`
	Resource  string    `json:"resource"`
	CreatedAt time.Time `json:"created_at"`
}

// ToResponse converts a Permission to PermissionResponse
func (p *Permission) ToResponse() PermissionResponse {
	return PermissionResponse{
		ID:        p.ID,
		Code:      p.Code,
		Name:      p.Name,
		Action:    p.Action,
		Resource:  p.Resource,
		CreatedAt: p.CreatedAt,
	}
}

// Validate validates permission data
func (p *Permission) Validate() error {
	if p.Code == "" {
		return errors.New("permission code is required")
	}
	if strings.TrimSpace(p.Code) == "" {
		return errors.New("permission code cannot be empty")
	}
	if len(p.Code) < 3 {
		return errors.New("permission code must be at least 3 characters")
	}
	if len(p.Code) > 30 {
		return errors.New("permission code must be at most 30 characters")
	}
	if !strings.ToLower(p.Code) == p.Code {
		return errors.New("permission code must be lowercase")
	}

	if p.Action == "" {
		return errors.New("permission action is required")
	}
	if strings.TrimSpace(p.Action) == "" {
		return errors.New("permission action cannot be empty")
	}

	if p.Resource == "" {
		return errors.New("permission resource is required")
	}
	if strings.TrimSpace(p.Resource) == "" {
		return errors.New("permission resource cannot be empty")
	}

	return nil
}

// FromDBRow creates a Permission from a database row
func FromDBRowPermission(row *sqlx.Row) (*Permission, error) {
	var p Permission
	err := row.Scan(
		&p.ID,
		&p.Code,
		&p.Name,
		&p.Action,
		&p.Resource,
		&p.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scanning permission row: %w", err)
	}
	return &p, nil
}

// FromDBRowsPermissions creates Permissions from multiple database rows
func FromDBRowsPermissions(rows *sqlx.Rows) ([]*Permission, error) {
	var perms []*Permission
	for rows.Next() {
		var p Permission
		err := rows.Scan(
			&p.ID,
			&p.Code,
			&p.Name,
			&p.Action,
			&p.Resource,
			&p.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning permission row: %w", err)
		}
		perms = append(perms, &p)
	}
	return perms, rows.Err()
}

// GetPermissionName returns the display name for a permission code
GetPermissionName(code string) string {
	parts := strings.SplitN(code, ":", 2)
	if len(parts) == 2 {
		return fmt.Sprintf("%s %s", parts[0], parts[1])
	}
	return code
}

// PermissionRepository defines the interface for permission data operations
type PermissionRepository interface {
	Create(*Permission) error
	Update(code string) error
	Delete(code string) error
	GetByCode(string) (*Permission, error)
	GetAll() ([]*Permission, error)
}

// PermissionService defines the service layer for permission operations
type PermissionService interface {
	Create(*PermissionCreate) (*PermissionResponse, error)
	Update(code string, *PermissionUpdate) (*PermissionResponse, error)
	Delete(code string) error
	Get(code string) (*PermissionResponse, error)
	GetAll() ([]*PermissionResponse, error)
}

// UserRole represents the assignment of a role to a user
type UserRole struct {
	ID        string    `db:"id" json:"id"`
	UserID    string    `db:"user_id" json:"-"`
	RoleCode  string    `db:"role_code" json:"-"`
	AssignedAt time.Time `db:"assigned_at" json:"assigned_at"`
	AssignedBy string    `db:"assigned_by" json:"-"`
}

// UserRoleCreate represents the data needed to assign a role to a user
type UserRoleCreate struct {
	RoleCode string `json:"role_code" validate:"required,oneof=superadmin admin dosen mahasiswa ketuaprodi_* staftprodi_* dosen_* mahasiswa_*"`
}

// UserRoleResponse represents the response data for a user role
type UserRoleResponse struct {
	ID        string    `json:"id"`
	RoleCode  string    `json:"role_code"`
	RoleName  string    `json:"role_name"`
	AssignedAt time.Time `json:"assigned_at"`
	AssignedBy string    `json:"assigned_by,omitempty"`
}

// ToResponse converts a UserRole to UserRoleResponse
func (ur *UserRole) ToResponse() UserRoleResponse {
	return UserRoleResponse{
		ID:        ur.ID,
		RoleCode:  ur.RoleCode,
		RoleName:  rbac.GetRoleName(ur.RoleCode),
		AssignedAt: ur.AssignedAt,
		AssignedBy: ur.AssignedBy,
	}
}

// FromDBRow creates a UserRole from a database row
func FromDBRowUserRole(row *sqlx.Row) (*UserRole, error) {
	var ur UserRole
	var assignedBy sql.NullString
	var assignedAt time.Time

	err := row.Scan(
		&ur.ID,
		&ur.UserID,
		&ur.RoleCode,
		&assignedAt,
		&assignedBy,
	)
	if err != nil {
		return nil, fmt.Errorf("scanning user role row: %w", err)
	}

	ur.AssignedAt = assignedAt
	if assignedBy.Valid {
		ur.AssignedBy = assignedBy.String
	}
	return &ur, nil
}

// FromDBRowsUserRoles creates UserRoles from multiple database rows
func FromDBRowsUserRoles(rows *sqlx.Rows) ([]*UserRole, error) {
	var roles []*UserRole
	for rows.Next() {
		var ur UserRole
		var assignedBy sql.NullString
		var assignedAt time.Time

		err := rows.Scan(
			&ur.ID,
			&ur.UserID,
			&ur.RoleCode,
			&assignedAt,
			&assignedBy,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning user role row: %w", err)
		}

		ur.AssignedAt = assignedAt
		if assignedBy.Valid {
			ur.AssignedBy = assignedBy.String
		}
		roles = append(roles, &ur)
	}
	return roles, rows.Err()
}

// AssignRole assigns a role to a user
func AssignRole(db *sqlx.DB, userID, roleCode, assignedBy string) error {
	now := time.Now().UTC()

	// Check if role exists
	_, err := rbac.GetRole(roleCode)
	if err != nil {
		return fmt.Errorf("role not found: %w", err)
	}

	_, err = db.Exec(
		"INSERT INTO user_roles (user_id, role_code, assigned_at, assigned_by) VALUES (?, ?, ?, ?)",
		userID, roleCode, now, assignedBy,
	)
	if err != nil {
		return fmt.Errorf("assigning role: %w", err)
	}

	return nil
}

// GetRolesByUser retrieves all roles for a user
func GetRolesByUser(db *sqlx.DB, userID string) ([]*UserRole, error) {
	var roles []*UserRole
	query := "SELECT id, user_id, role_code, assigned_at, assigned_by FROM user_roles WHERE user_id = ? ORDER BY assigned_at DESC"
	err := db.Select(&roles, query, userID)
	if err != nil {
		return nil, fmt.Errorf("getting roles by user: %w", err)
	}
	return roles, nil
}

// HasRole checks if a user has a specific role
func HasRole(db *sqlx.DB, userID, roleCode string) (bool, error) {
	var count int
	err := db.Get(&count, "SELECT COUNT(*) FROM user_roles WHERE user_id = ? AND role_code = ?", userID, roleCode)
	if err != nil {
		return false, fmt.Errorf("checking user role: %w", err)
	}
	return count > 0, nil
}

// RevokeRole revokes a role from a user
func RevokeRole(db *sqlx.DB, userID, roleCode string) error {
	result, err := db.Exec(
		"DELETE FROM user_roles WHERE user_id = ? AND role_code = ?",
		userID, roleCode,
	)
	if err != nil {
		return fmt.Errorf("revoking role: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("user role not found: user %s, role %s", userID, roleCode)
	}

	return nil
}

// GetEffectiveRole returns the most specific (lowest) role a user has
func GetEffectiveRole(db *sqlx.DB, userID string) (string, error) {
	roles, err := GetRolesByUser(db, userID)
	if err != nil {
		return "", fmt.Errorf("getting effective role: %w", err)
	}

	if len(roles) == 0 {
		return "", nil // No roles assigned
	}

	// Return the role with the lowest hierarchical level (most specific)
	var effectiveRole string
	effectiveLevel := 99

	for _, role := range roles {
		level := rbac.RoleLevel(role.RoleCode)
		if level < effectiveLevel {
			effectiveLevel = level
			effectiveRole = role.RoleCode
		}
	}

	return effectiveRole, nil
}

// UserSession represents the session data for a logged-in user
type UserSession struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	Email    string `json:"email"`
	ExpiresAt time.Time `json:"expires_at"`
}

// ToMap converts UserSession to a map
func (s *UserSession) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"username": s.Username,
		"role":     s.Role,
		"email":    s.Email,
		"expires_at": s.ExpiresAt,
	}
}

// FromMap creates UserSession from a map
func FromMap(m map[string]interface{}) *UserSession {
	return &UserSession{
		Username: m["username"].(string),
		Role:     m["role"].(string),
		Email:    m["email"].(string),
		ExpiresAt: m["expires_at"].(time.Time),
	}
}
