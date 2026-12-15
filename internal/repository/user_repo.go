package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/rpl/rpl-web/internal/model"
	"github.com/rpl/rpl-web/internal/rbac"
)

// UserRepository menyimpan operasi data akun dan hak akses.
type UserRepository struct {
	db *sqlx.DB
}

// NewUserRepository membuat repository user.
func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create menyimpan user baru dan langsung memberi satu hak akses.
func (r *UserRepository) Create(ctx context.Context, u *model.User, roleCode string, prodiID *int64) (int64, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("memulai transaksi: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, "INSERT INTO `user` (username, email, password_hash, nama_lengkap) VALUES (?, ?, ?, ?)",
		u.Username, u.Email, u.PasswordHash, u.NamaLengkap)
	if err != nil {
		return 0, fmt.Errorf("menyimpan user: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("membaca id user: %w", err)
	}

	var prodi any
	if prodiID != nil {
		prodi = *prodiID
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO user_hak_akses (user_id, hak_akses_id, prodi_id)
		SELECT ?, id, ? FROM hak_akses WHERE code = ?`,
		id, prodi, roleCode); err != nil {
		return 0, fmt.Errorf("memberi hak akses: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit user: %w", err)
	}
	return id, nil
}

// GetByUsername mengambil user berdasarkan username.
func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	var u model.User
	err := r.db.GetContext(ctx, &u,
		"SELECT id, username, email, password_hash, nama_lengkap, is_active, created_at, updated_at FROM `user` WHERE username = ?",
		username)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.WrapNotFound("user")
	}
	if err != nil {
		return nil, fmt.Errorf("mengambil user: %w", err)
	}
	return &u, nil
}

// GetByID mengambil user berdasarkan id.
func (r *UserRepository) GetByID(ctx context.Context, id int64) (*model.User, error) {
	var u model.User
	err := r.db.GetContext(ctx, &u,
		"SELECT id, username, email, password_hash, nama_lengkap, is_active, created_at, updated_at FROM `user` WHERE id = ?", id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.WrapNotFound("user")
	}
	if err != nil {
		return nil, fmt.Errorf("mengambil user: %w", err)
	}
	return &u, nil
}

// FindPrincipal memuat hak akses dan permission efektif seorang user.
// Jika user punya lebih dari satu hak akses, dipilih level terkecil.
func (r *UserRepository) FindPrincipal(ctx context.Context, userID int64) (*rbac.Principal, error) {
	var row struct {
		ID        int64          `db:"id"`
		Username  string         `db:"username"`
		RoleID    sql.NullInt64  `db:"role_id"`
		RoleCode  sql.NullString `db:"role_code"`
		ProdiID   sql.NullInt64  `db:"prodi_id"`
		ProdiCode sql.NullString `db:"prodi_code"`
		IsActive  bool           `db:"is_active"`
	}
	err := r.db.GetContext(ctx, &row, `
		SELECT u.id, u.username, u.is_active,
		       h.id AS role_id, h.code AS role_code,
		       uh.prodi_id, ps.code AS prodi_code
		FROM `+"`user`"+` u
		LEFT JOIN user_hak_akses uh ON uh.user_id = u.id
		LEFT JOIN hak_akses h ON h.id = uh.hak_akses_id
		LEFT JOIN program_studi ps ON ps.id = uh.prodi_id
		WHERE u.id = ?
		ORDER BY h.level ASC
		LIMIT 1`, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.WrapNotFound("user")
	}
	if err != nil {
		return nil, fmt.Errorf("mengambil principal: %w", err)
	}
	if !row.IsActive {
		return nil, fmt.Errorf("akun tidak aktif")
	}
	if !row.RoleCode.Valid {
		return nil, fmt.Errorf("user belum memiliki hak akses")
	}

	p := &rbac.Principal{
		UserID:      row.ID,
		Username:    row.Username,
		Role:        row.RoleCode.String,
		Permissions: make(map[string]bool),
	}
	if row.ProdiID.Valid {
		p.ProdiID = row.ProdiID.Int64
	}
	if row.ProdiCode.Valid {
		p.ProdiCode = row.ProdiCode.String
	}

	var perms []string
	if err := r.db.SelectContext(ctx, &perms, `
		SELECT p.code FROM permission p
		JOIN hak_akses_permission hp ON hp.permission_id = p.id
		WHERE hp.hak_akses_id = ?`, row.RoleID.Int64); err != nil {
		return nil, fmt.Errorf("mengambil permission: %w", err)
	}
	for _, code := range perms {
		p.Permissions[code] = true
	}
	return p, nil
}

// ExistsByUsernameOrEmail mengecek duplikat akun.
func (r *UserRepository) ExistsByUsernameOrEmail(ctx context.Context, username, email string) (bool, error) {
	var count int
	if err := r.db.GetContext(ctx, &count,
		"SELECT COUNT(*) FROM `user` WHERE username = ? OR email = ?", username, email); err != nil {
		return false, fmt.Errorf("cek duplikat user: %w", err)
	}
	return count > 0, nil
}

// ListUsers mengambil daftar pengguna beserta role dan kode prodi.
func (r *UserRepository) ListUsers(ctx context.Context) ([]model.UserListItem, error) {
	rows := make([]model.UserListItem, 0)
	if err := r.db.SelectContext(ctx, &rows, `
		SELECT u.id, u.username, u.email, u.nama_lengkap, u.is_active,
		       COALESCE(h.code, '') AS role,
		       COALESCE(ps.code, '') AS prodi_code
		FROM `+"`user`"+` u
		LEFT JOIN user_hak_akses uh ON uh.user_id = u.id
		LEFT JOIN hak_akses h ON h.id = uh.hak_akses_id
		LEFT JOIN program_studi ps ON ps.id = uh.prodi_id
		ORDER BY u.id`); err != nil {
		return nil, fmt.Errorf("mengambil daftar user: %w", err)
	}
	return rows, nil
}

// ListProgramStudi mengambil semua program studi.
func (r *UserRepository) ListProgramStudi(ctx context.Context) ([]model.ProgramStudi, error) {
	var rows []model.ProgramStudi
	if err := r.db.SelectContext(ctx, &rows, "SELECT id, code, name FROM program_studi ORDER BY id"); err != nil {
		return nil, fmt.Errorf("mengambil program studi: %w", err)
	}
	return rows, nil
}

// FindProgramStudiByCode mencari program studi berdasarkan kode.
func (r *UserRepository) FindProgramStudiByCode(ctx context.Context, code string) (*model.ProgramStudi, error) {
	var p model.ProgramStudi
	err := r.db.GetContext(ctx, &p, "SELECT id, code, name FROM program_studi WHERE code = ?", code)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.WrapNotFound("program studi")
	}
	if err != nil {
		return nil, fmt.Errorf("mengambil program studi: %w", err)
	}
	return &p, nil
}
