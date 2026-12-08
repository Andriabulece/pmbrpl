package database

import (
	"io/fs"
	"strings"
	"testing"
)

func TestSplitStatements(t *testing.T) {
	script := `
		-- komentar diabaikan
		CREATE TABLE a (id INT);
		CREATE TABLE b (id INT);
	`
	stmts := SplitStatements(script)
	if len(stmts) != 2 {
		t.Fatalf("jumlah statement = %d, want 2", len(stmts))
	}
	if !strings.HasPrefix(stmts[0], "CREATE TABLE a") {
		t.Errorf("statement pertama salah: %q", stmts[0])
	}
}

func TestMigrationsContainRequiredTables(t *testing.T) {
	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		t.Fatalf("membaca migrasi: %v", err)
	}
	if len(entries) < 2 {
		t.Fatalf("migrasi kurang: %d file", len(entries))
	}

	content, err := migrationsFS.ReadFile("migrations/0001_init.sql")
	if err != nil {
		t.Fatalf("membaca migrasi init: %v", err)
	}
	sql := string(content)

	required := []string{
		"`user`", "`hak_akses`", "`permission`", "`hak_akses_permission`",
		"`user_hak_akses`", "`program_studi`", "`pendaftaran`", "`assesmen`",
		"`pengalaman_kerja`", "`berkas`",
	}
	for _, table := range required {
		if !strings.Contains(sql, table) {
			t.Errorf("tabel %s tidak ada di migrasi", table)
		}
	}
}

func TestSeedMigrationsContainAllRoles(t *testing.T) {
	content, err := migrationsFS.ReadFile("migrations/0002_seed_rbac.sql")
	if err != nil {
		t.Fatalf("membaca migrasi seed: %v", err)
	}
	sql := string(content)

	roles := []string{
		"superadmin", "admin", "dekan", "wakil_dekan", "ka_bagtu",
		"keuangan", "ka_prodi", "staft_prodi", "dosen", "mahasiswa",
	}
	for _, role := range roles {
		if !strings.Contains(sql, "'"+role+"'") {
			t.Errorf("role %s tidak ada di seed", role)
		}
	}

	for _, prodi := range []string{"IP", "HI", "MIP", "MHI", "S3IP"} {
		if !strings.Contains(sql, "'"+prodi+"'") {
			t.Errorf("prodi %s tidak ada di seed", prodi)
		}
	}
}
