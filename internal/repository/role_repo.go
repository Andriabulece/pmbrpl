package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"log"

	"github.com/rpl/rpl-web/internal/model"
	"github.com/jmoiron/sqlx"
)

// RoleRepository implements model.RoleRepository
type RoleRepository struct {
	db *sqlx.DB
}

// NewRoleRepository creates a new RoleRepository
func NewRoleRepository(db *sqlx.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

// Create creates a new role
func (r *RoleRepository) Create(role *model.Role) error {
	if err := role.Validate(); err != nil {
		return fmt.Errorf("validating role: %w", err)
	}

	// Check if role code already exists
	var exists int
	err := r.db.Get(&exists, "SELECT COUNT(*) FROM roles WHERE code = ?", role.Code)
	if err != nil {
		return fmt.Errorf("checking role existence: %w", err)
	}
	if exists > 0 {
		return fmt.Errorf("role already exists: %s", role.Code)
	}

	// Set defaults
	now := time.Now().UTC()
	role.CreatedAt = now
	role.UpdatedAt = now

	// Insert role
	_, err = r.db.Exec(
		"INSERT INTO roles (code, name, created_at, updated_at) VALUES (?, ?, ?, ?)",
		role.Code,
		role.Name,
		role.CreatedAt,
		role.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("creating role: %w", err)
	}

	log.Printf("Role created: %s (%s)", role.Name, role.Code)
	return nil
}

// Update updates an existing role
func (r *RoleRepository) Update(role *model.Role) error {
	if err := role.Validate(); err != nil {
		return fmt.Errorf("validating role: %w", err)
	}

	role.UpdatedAt = time.Now().UTC()

	// Check if role exists
	var exists int
	err := r.db.Get(&exists, "SELECT COUNT(*) FROM roles WHERE code = ?", role.Code)
	if err != nil {
		return fmt.Errorf("checking role existence: %w", err)
	}
	if exists == 0 {
		return fmt.Errorf("role not found: %s", role.Code)
	}

	_, err = r.db.Exec(
		"UPDATE roles SET name = ?, updated_at = ? WHERE code = ?",
		role.Name,
		role.UpdatedAt,
		role.Code,
	)
	if err != nil {
		return fmt.Errorf("updating role: %w", err)
	}

	log.Printf("Role updated: %s (%s)", role.Name, role.Code)
	return nil
}

// Delete deletes a role
func (r *RoleRepository) Delete(code string) error {
	// Check if role can be deleted (not in hierarchy or used by users)
	var count int
	err := r.db.Get(&count, "SELECT COUNT(*) FROM user_roles WHERE role_code = ?", code)
	if err != nil {
		return fmt.Errorf("checking role usage: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("cannot delete role: %s is assigned to %d user(s)", code, count)
	}

	result, err := r.db.Exec("DELETE FROM roles WHERE code = ?", code)
	if err != nil {
		return fmt.Errorf("deleting role: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("role not found: %s", code)
	}

	log.Printf("Role deleted: %s", code)
	return nil
}

// GetByCode retrieves a role by code
func (r *RoleRepository) GetByCode(code string) (*model.Role, error) {
	var role model.Role
	var parentSQL sql.NullString

	err := r.db.Get(&role, "SELECT id, code, name, created_at, updated_at FROM roles WHERE code = ?", code)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("role not found: %s", code)
		}
		return nil, fmt.Errorf("querying role by code: %w", err)
	}

	if parentSQL.Valid {
		role.Parent = &parentSQL.String
	}
	return &role, nil
}

// GetAll retrieves all roles
func (r *RoleRepository) GetAll() ([]*model.Role, error) {
	rows, err := r.db.Queryx("SELECT id, code, name, created_at, updated_at FROM roles ORDER BY code")
	if err != nil {
		return nil, fmt.Errorf("querying all roles: %w", err)
	}
	defer rows.Close()

	var roles []*model.Role
	for rows.Next() {
		var role model.Role
		var parentSQL sql.NullString

		err := rows.Scan(
			&role.ID,
			&role.Code,
			&role.Name,
			&role.CreatedAt,
			&role.UpdatedAt,
			&parentSQL,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning role: %w", err)
		}

		if parentSQL.Valid {
			role.Parent = &parentSQL.String
		}
		roles = append(roles, &role)
	}
	return roles, rows.Err()
}

// GetByHierarchyLevel retrieves roles by hierarchical level
func (r *RoleRepository) GetByHierarchyLevel(level int) ([]*model.Role, error) {
	query := fmt.Sprintf("SELECT id, code, name, created_at, updated_at FROM roles WHERE level_code = ? ORDER BY code", level)
	// This is a simplified version - in production, you'd have a level column
	// For now, return all roles and filter
	return r.GetAll()
}

// TableName returns the database table name
func (r *RoleRepository) TableName() string {
	return "roles"
}

// SeedRoles seeds the default roles into the database
func SeedRoles(db *sqlx.DB) error {
	repo := NewRoleRepository(db)

	// Check if roles already exist
	var count int
	err := repo.db.Get(&count, "SELECT COUNT(*) FROM roles")
	if err != nil {
		return fmt.Errorf("checking roles: %w", err)
	}
	if count > 0 {
		log.Println("Roles already seeded, skipping")
		return nil
	}

	// Create default roles from the hierarchy
	defaultRoles := []model.Role{
		{Code: "superadmin", Name: "Super Admin"},
		{Code: "admin", Name: "Admin"},
		{Code: "dekan", Name: "Dekan"},
		{Code: "wakildekan", Name: "Wakil Dekan"},
		{Code: "kabag_tu", Name: "Kabag TU"},
		{Code: "keuangan", Name: "Keuangan"},
		{Code: "ketuaprodi", Name: "Ketua Program Studi"},
		{Code: "staftprodi", Name: "Staf Program Studi"},
		{Code: "dosen", Name: "Dosen"},
		{Code: "mahasiswa", Name: "Mahasiswa"},
	}

	for _, role := range defaultRoles {
		if err := repo.Create(&role); err != nil {
			return fmt.Errorf("seeding role %s: %w", role.Code, err)
		}
	}

	log.Println("Default roles seeded successfully")
	return nil
}

// SeedProgramRoles seeds program-specific roles
func SeedProgramRoles(db *sqlx.DB) error {
	repo := NewRoleRepository(db)

	// Check if program roles already exist
	var count int
	err := repo.db.Get(&count, "SELECT COUNT(*) FROM roles WHERE code LIKE 'ketuaprodi_%' OR code LIKE 'staftprodi_%' OR code LIKE 'dosen_%' OR code LIKE 'mahasiswa_%'")
	if err != nil {
		return fmt.Errorf("checking program roles: %w", err)
	}
	if count > 0 {
		log.Println("Program roles already seeded, skipping")
		return nil
	}

	programCodes := []string{"IP", "HI", "MIP", "MHI", "S3IP"}

	for _, code := range programCodes {
		// Create Ketua Prodi role
		ketua := model.Role{
			Code: fmt.Sprintf("ketuaprodi_%s", code),
			Name: fmt.Sprintf("Ketua Prodi %s", code),
		}
		if err := repo.Create(&ketua); err != nil {
			return fmt.Errorf("seeding ketua role %s: %w", ketua.Code, err)
		}

		// Create Staf Prodi role
		staft := model.Role{
			Code: fmt.Sprintf("staftprodi_%s", code),
			Name: fmt.Sprintf("Staf Prodi %s", code),
		}
		if err := repo.Create(&staft); err != nil {
			return fmt.Errorf("seeding staft role %s: %w", staft.Code, err)
		}

		// Create Dosen role
		dosen := model.Role{
			Code: fmt.Sprintf("dosen_%s", code),
			Name: fmt.Sprintf("Dosen %s", code),
		}
		if err := repo.Create(&dosen); err != nil {
			return fmt.Errorf("seeding dosen role %s: %w", dosen.Code, err)
		}

		// Create Mahasiswa role
		mahasiswa := model.Role{
			Code: fmt.Sprintf("mahasiswa_%s", code),
			Name: fmt.Sprintf("Mahasiswa %s", code),
		}
		if err := repo.Create(&mahasiswa); err != nil {
			return fmt.Errorf("seeding mahasiswa role %s: %w", mahasiswa.Code, err)
		}
	}

	log.Println("Program-specific roles seeded successfully")
	return nil
}
