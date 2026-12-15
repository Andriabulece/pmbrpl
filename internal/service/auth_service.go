package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/rpl/rpl-web/internal/auth"
	"github.com/rpl/rpl-web/internal/model"
	"github.com/rpl/rpl-web/internal/rbac"
	"github.com/rpl/rpl-web/internal/repository"
)

// AuthService menangani registrasi dan login mahasiswa.
type AuthService struct {
	users  *repository.UserRepository
	secret string
	ttl    time.Duration
}

// NewAuthService membuat AuthService.
func NewAuthService(users *repository.UserRepository, secret string, ttl time.Duration) *AuthService {
	return &AuthService{users: users, secret: secret, ttl: ttl}
}

// Register membuat akun mahasiswa baru. Role mahasiswa bersifat self-service,
// sehingga registrasi hanya boleh menghasilkan role tersebut.
func (s *AuthService) Register(ctx context.Context, req model.RegisterRequest) (*model.User, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	username := strings.TrimSpace(req.Username)
	email := strings.ToLower(strings.TrimSpace(req.Email))

	exists, err := s.users.ExistsByUsernameOrEmail(ctx, username, email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("%w: username atau email sudah dipakai", ErrConflict)
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	u := &model.User{
		Username:     username,
		Email:        email,
		PasswordHash: hash,
		NamaLengkap:  strings.TrimSpace(req.NamaLengkap),
	}
	if _, err := s.users.Create(ctx, u, rbac.RoleMahasiswa, nil); err != nil {
		return nil, err
	}
	created, err := s.users.GetByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	return created, nil
}

// Login memvalidasi kredensial dan menerbitkan token JWT.
func (s *AuthService) Login(ctx context.Context, req model.LoginRequest) (*model.LoginResponse, error) {
	u, err := s.users.GetByUsername(ctx, strings.TrimSpace(req.Username))
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, fmt.Errorf("%w: username atau password salah", ErrForbidden)
		}
		return nil, err
	}
	if !u.IsActive {
		return nil, fmt.Errorf("%w: akun tidak aktif", ErrForbidden)
	}
	if !auth.CheckPassword(req.Password, u.PasswordHash) {
		return nil, fmt.Errorf("%w: username atau password salah", ErrForbidden)
	}

	p, err := s.users.FindPrincipal(ctx, u.ID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrForbidden, err)
	}

	token, err := auth.IssueToken(s.secret, auth.Claims{
		UserID:    u.ID,
		Username:  u.Username,
		Role:      p.Role,
		ProdiID:   p.ProdiID,
		ProdiCode: p.ProdiCode,
	}, s.ttl)
	if err != nil {
		return nil, err
	}

	u.ProgramStudi = p.ProdiCode

	return &model.LoginResponse{
		Token: token,
		User:  u,
		Role:  p.Role,
		Prodi: p.ProdiCode,
	}, nil
}
