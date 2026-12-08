// Package rbac berisi aturan otorisasi berbasis peran (RBAC) beserta cakupan
// program studi. Matriks permission disimpan di database (tabel hak_akses dan
// permission), sedangkan paket ini hanya mengevaluasi hasilnya.
package rbac

// Role code yang dikenal aplikasi.
const (
	RoleSuperadmin = "superadmin"
	RoleAdmin      = "admin"
	RoleDekan      = "dekan"
	RoleWakilDekan = "wakil_dekan"
	RoleKaBagtu    = "ka_bagtu"
	RoleKeuangan   = "keuangan"
	RoleKaProdi    = "ka_prodi"
	RoleStaffProdi = "staft_prodi"
	RoleDosen      = "dosen"
	RoleMahasiswa  = "mahasiswa"
)

// Permission yang dipakai aplikasi. Nilai harus sama dengan isi tabel
// permission pada migrasi.
const (
	PermAll                 = "*"
	PermUserManage          = "user:manage"
	PermRoleManage          = "role:manage"
	PermPendaftaranCreate   = "pendaftaran:create"
	PermPendaftaranRead     = "pendaftaran:read"
	PermPendaftaranReadAll  = "pendaftaran:read_all"
	PermPendaftaranUpdate   = "pendaftaran:update"
	PermPendaftaranReview   = "pendaftaran:review"
	PermBerkasUpload        = "berkas:upload"
	PermBerkasRead          = "berkas:read"
	PermBerkasReadAll       = "berkas:read_all"
	PermBerkasVerify        = "berkas:verify"
	PermBerkasVerifyPayment = "berkas:verify_payment"
	PermAssesmenCreate      = "assesmen:create"
	PermAssesmenRead        = "assesmen:read"
	PermPengalamanManage    = "pengalaman:manage"
	PermPengalamanRead      = "pengalaman:read"
)

// Principal adalah identitas pengguna yang sudah terautentikasi beserta
// permission efektif miliknya.
type Principal struct {
	UserID      int64
	Username    string
	Role        string
	ProdiID     int64
	ProdiCode   string
	Permissions map[string]bool
}

// Can memeriksa apakah principal memiliki permission tertentu.
func (p *Principal) Can(perm string) bool {
	if p == nil {
		return false
	}
	if p.Permissions[PermAll] {
		return true
	}
	return p.Permissions[perm]
}

// Scope menyatakan luas data yang boleh diakses untuk sebuah permission.
type Scope int

const (
	ScopeNone Scope = iota
	ScopeOwn
	ScopeProdi
	ScopeAll
)

// Scope mengembalikan cakupan akses sebuah permission untuk principal ini.
func (p *Principal) Scope(perm string) Scope {
	if !p.Can(perm) {
		return ScopeNone
	}
	switch p.Role {
	case RoleMahasiswa:
		return ScopeOwn
	case RoleKaProdi, RoleStaffProdi, RoleDosen:
		if p.ProdiID == 0 {
			return ScopeNone
		}
		return ScopeProdi
	default:
		return ScopeAll
	}
}

// Allows memeriksa akses ke satu baris data berdasarkan permission, pemilik
// data, dan program studi data tersebut.
func (p *Principal) Allows(perm string, ownerID, dataProdiID int64) bool {
	switch p.Scope(perm) {
	case ScopeAll:
		return true
	case ScopeProdi:
		return p.ProdiID != 0 && p.ProdiID == dataProdiID
	case ScopeOwn:
		return p.UserID != 0 && p.UserID == ownerID
	default:
		return false
	}
}

// IsKnownRole memeriksa apakah kode role termasuk role yang didukung.
func IsKnownRole(code string) bool {
	switch code {
	case RoleSuperadmin, RoleAdmin, RoleDekan, RoleWakilDekan, RoleKaBagtu,
		RoleKeuangan, RoleKaProdi, RoleStaffProdi, RoleDosen, RoleMahasiswa:
		return true
	default:
		return false
	}
}

// IsScopedRole menandai role yang wajib memiliki cakupan program studi.
func IsScopedRole(code string) bool {
	switch code {
	case RoleKaProdi, RoleStaffProdi, RoleDosen:
		return true
	default:
		return false
	}
}
