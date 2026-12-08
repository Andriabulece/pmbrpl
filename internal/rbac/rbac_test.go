package rbac

import "testing"

func principal(role string, prodiID int64, perms ...string) *Principal {
	p := &Principal{Role: role, UserID: 7, ProdiID: prodiID, Permissions: map[string]bool{}}
	for _, code := range perms {
		p.Permissions[code] = true
	}
	return p
}

func TestScopeMahasiswaIsOwn(t *testing.T) {
	p := principal(RoleMahasiswa, 0, PermPendaftaranRead)

	if got := p.Scope(PermPendaftaranRead); got != ScopeOwn {
		t.Fatalf("scope = %v, want ScopeOwn", got)
	}
	if !p.Allows(PermPendaftaranRead, 7, 3) {
		t.Error("mahasiswa harus bisa membaca pendaftaran miliknya")
	}
	if p.Allows(PermPendaftaranRead, 8, 3) {
		t.Error("mahasiswa tidak boleh membaca pendaftaran orang lain")
	}
}

func TestScopeProdi(t *testing.T) {
	p := principal(RoleKaProdi, 2, PermPendaftaranRead)

	if got := p.Scope(PermPendaftaranRead); got != ScopeProdi {
		t.Fatalf("scope = %v, want ScopeProdi", got)
	}
	if !p.Allows(PermPendaftaranRead, 99, 2) {
		t.Error("ka_prodi harus bisa membaca data di prodinya")
	}
	if p.Allows(PermPendaftaranRead, 99, 3) {
		t.Error("ka_prodi tidak boleh membaca data prodi lain")
	}
}

func TestScopedRoleWithoutProdiDenied(t *testing.T) {
	p := principal(RoleDosen, 0, PermPendaftaranRead)
	if p.Allows(PermPendaftaranRead, 1, 1) {
		t.Error("role ter-scope tanpa prodi harus ditolak")
	}
}

func TestDekanReadsAll(t *testing.T) {
	p := principal(RoleDekan, 0, PermPendaftaranReadAll)
	if got := p.Scope(PermPendaftaranReadAll); got != ScopeAll {
		t.Fatalf("scope = %v, want ScopeAll", got)
	}
	if !p.Allows(PermPendaftaranReadAll, 99, 4) {
		t.Error("dekan harus bisa membaca semua data")
	}
}

func TestSuperadminWildcard(t *testing.T) {
	p := principal(RoleSuperadmin, 0, PermAll)
	if !p.Can("apa:saja") {
		t.Error("wildcard harus mengizinkan semua permission")
	}
	if p.Scope("apa:saja") != ScopeAll {
		t.Error("superadmin harus punya cakupan semua data")
	}
}

func TestMissingPermission(t *testing.T) {
	p := principal(RoleMahasiswa, 0, PermPendaftaranRead)
	if p.Can(PermUserManage) {
		t.Error("mahasiswa tidak boleh punya user:manage")
	}
	if p.Scope(PermUserManage) != ScopeNone {
		t.Error("permission yang tidak dimiliki harus ScopeNone")
	}
}

func TestRoleValidation(t *testing.T) {
	if !IsKnownRole(RoleStaffProdi) {
		t.Error("staft_prodi harus role yang dikenal")
	}
	if IsKnownRole("operator") {
		t.Error("operator bukan role yang dikenal")
	}
	if !IsScopedRole(RoleDosen) || IsScopedRole(RoleAdmin) {
		t.Error("hanya ka_prodi/staft_prodi/dosen yang ter-scope prodi")
	}
}
