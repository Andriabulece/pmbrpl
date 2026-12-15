package database

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rpl/rpl-web/internal/auth"
	"github.com/rpl/rpl-web/internal/config"

	_ "github.com/go-sql-driver/mysql"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Connect opens a MySQL connection pool using environment-based config.
func Connect(ctx context.Context, cfg config.Database) (*sqlx.DB, error) {
	db, err := sqlx.Open("mysql", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("membuka koneksi mysql: %w", err)
	}
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(1 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping mysql: %w", err)
	}
	return db, nil
}

// Migrate applies every embedded migration exactly once, in file name order.
func Migrate(ctx context.Context, db *sqlx.DB) error {
	if _, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) NOT NULL PRIMARY KEY,
			applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("membuat tabel schema_migrations: %w", err)
	}

	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("membaca folder migrasi: %w", err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	for _, name := range names {
		var applied int
		if err := db.GetContext(ctx, &applied,
			"SELECT COUNT(*) FROM schema_migrations WHERE version = ?", name); err != nil {
			return fmt.Errorf("cek migrasi %s: %w", name, err)
		}
		if applied > 0 {
			continue
		}

		raw, err := migrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("membaca migrasi %s: %w", name, err)
		}

		if err := runMigration(ctx, db, name, string(raw)); err != nil {
			return err
		}
		log.Printf("migrasi diterapkan: %s", name)
	}
	return nil
}

func runMigration(ctx context.Context, db *sqlx.DB, name, script string) error {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("memulai transaksi migrasi %s: %w", name, err)
	}
	defer tx.Rollback()

	for _, stmt := range SplitStatements(script) {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("menjalankan migrasi %s: %w", name, err)
		}
	}
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO schema_migrations (version) VALUES (?)", name); err != nil {
		return fmt.Errorf("mencatat migrasi %s: %w", name, err)
	}
	return tx.Commit()
}

// SplitStatements memecah file SQL menjadi statement individual. Komentar
// baris (-- ...) dibuang dan pemisah dilakukan pada karakter ';'.
func SplitStatements(script string) []string {
	var cleaned strings.Builder
	for _, line := range strings.Split(script, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "--") {
			continue
		}
		cleaned.WriteString(line)
		cleaned.WriteString("\n")
	}

	var statements []string
	for _, part := range strings.Split(cleaned.String(), ";") {
		if stmt := strings.TrimSpace(part); stmt != "" {
			statements = append(statements, stmt)
		}
	}
	return statements
}

// SeedSuperAdmin memastikan akun superadmin dari SUPERADMIN_USERNAME selalu
// tersedia. Akun dibuat (atau diberi hak akses superadmin bila username sudah
// dipakai) tanpa peduli apakah tabel user sudah berisi data lain. Dengan
// begitu, database lama yang sudah terisi seed tidak lagi melewatkan pembuatan
// superadmin.
func SeedSuperAdmin(ctx context.Context, db *sqlx.DB) error {
	username := os.Getenv("SUPERADMIN_USERNAME")
	if username == "" {
		username = "superadmin"
	}
	email := os.Getenv("SUPERADMIN_EMAIL")
	if email == "" {
		email = "superadmin@example.com"
	}

	var count int
	if err := db.GetContext(ctx, &count, `
		SELECT COUNT(*)
		FROM `+"`user`"+` u
		JOIN user_hak_akses uh ON uh.user_id = u.id
		JOIN hak_akses h ON h.id = uh.hak_akses_id
		WHERE u.username = ? AND h.code = 'superadmin'`, username); err != nil {
		return fmt.Errorf("memeriksa superadmin: %w", err)
	}
	if count > 0 {
		return nil
	}

	password := os.Getenv("SUPERADMIN_PASSWORD")
	if password == "" {
		password = "Admin#12345"
		log.Println("PERINGATAN: SUPERADMIN_PASSWORD kosong, memakai password default. Ubah segera.")
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return fmt.Errorf("hash password superadmin: %w", err)
	}

	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("memulai transaksi seed: %w", err)
	}
	defer tx.Rollback()

	var userID int64
	err = tx.GetContext(ctx, &userID, "SELECT id FROM `user` WHERE username = ?", username)
	if errors.Is(err, sql.ErrNoRows) {
		res, insErr := tx.ExecContext(ctx,
			"INSERT INTO `user` (username, email, password_hash, nama_lengkap) VALUES (?, ?, ?, ?)",
			username, email, hash, "Super Admin")
		if insErr != nil {
			return fmt.Errorf("membuat superadmin: %w", insErr)
		}
		userID, err = res.LastInsertId()
		if err != nil {
			return fmt.Errorf("membaca id superadmin: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("mencari superadmin: %w", err)
	}

	// Beri hak akses superadmin bila belum dimiliki (idempoten).
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO user_hak_akses (user_id, hak_akses_id)
		SELECT ?, id FROM hak_akses WHERE code = 'superadmin'
		AND NOT EXISTS (
			SELECT 1 FROM user_hak_akses uh
			WHERE uh.user_id = ? AND uh.hak_akses_id = hak_akses.id
		)`, userID, userID); err != nil {
		return fmt.Errorf("memberi hak akses superadmin: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed: %w", err)
	}
	log.Printf("superadmin %q siap digunakan", username)
	return nil
}
