package model

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
)

// User adalah akun login aplikasi.
type User struct {
	ID           int64     `db:"id" json:"id"`
	Username     string    `db:"username" json:"username"`
	Email        string    `db:"email" json:"email"`
	PasswordHash string    `db:"password_hash" json:"-"`
	NamaLengkap  string    `db:"nama_lengkap" json:"nama_lengkap"`
	IsActive     bool      `db:"is_active" json:"is_active"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
	// ProgramStudi adalah kode prodi efektif pengguna. Tidak disimpan di tabel
	// user; diisi dari hak akses saat login / me.
	ProgramStudi string `db:"-" json:"program_studi,omitempty"`
}

// Validate memastikan data akun dasar valid.
func (u *User) Validate() error {
	var errs []error
	u.Username = strings.TrimSpace(u.Username)
	u.Email = strings.TrimSpace(strings.ToLower(u.Email))

	if len(u.Username) < 3 || len(u.Username) > 50 {
		errs = append(errs, errors.New("username harus 3-50 karakter"))
	}
	if strings.ContainsAny(u.Username, " \t") {
		errs = append(errs, errors.New("username tidak boleh mengandung spasi"))
	}
	if _, err := mail.ParseAddress(u.Email); err != nil {
		errs = append(errs, errors.New("format email tidak valid"))
	}
	return errors.Join(errs...)
}

// RegisterRequest adalah payload pendaftaran akun mahasiswa.
type RegisterRequest struct {
	Username    string `json:"username"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	NamaLengkap string `json:"nama_lengkap"`
}

// Validate memeriksa payload registrasi.
func (r *RegisterRequest) Validate() error {
	var errs []error
	if len(r.Password) < 8 {
		errs = append(errs, errors.New("password minimal 8 karakter"))
	}
	if strings.TrimSpace(r.NamaLengkap) == "" {
		errs = append(errs, errors.New("nama_lengkap wajib diisi"))
	}
	u := User{Username: r.Username, Email: r.Email}
	errs = append(errs, u.Validate())
	return errors.Join(errs...)
}

// LoginRequest adalah payload login.
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse dikembalikan setelah login berhasil.
type LoginResponse struct {
	Token string `json:"token"`
	User  *User  `json:"user"`
	Role  string `json:"role"`
	Prodi string `json:"prodi,omitempty"`
}

// UserListItem adalah baris ringkas daftar pengguna untuk halaman admin.
// Password hash sengaja tidak disertakan.
type UserListItem struct {
	ID          int64  `db:"id" json:"id"`
	Username    string `db:"username" json:"username"`
	Email       string `db:"email" json:"email"`
	NamaLengkap string `db:"nama_lengkap" json:"nama_lengkap"`
	Role        string `db:"role" json:"role"`
	ProdiCode   string `db:"prodi_code" json:"prodi_code"`
	IsActive    bool   `db:"is_active" json:"is_active"`
}

// ProgramStudi adalah daftar program studi yang didukung.
type ProgramStudi struct {
	ID   int64  `db:"id" json:"id"`
	Code string `db:"code" json:"code"`
	Name string `db:"name" json:"name"`
}

// ErrNotFound menandai data yang tidak ditemukan.
var ErrNotFound = errors.New("data tidak ditemukan")

// WrapNotFound menambahkan konteks pada error not found.
func WrapNotFound(entity string) error {
	return fmt.Errorf("%s: %w", entity, ErrNotFound)
}
