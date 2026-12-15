package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rpl/rpl-web/internal/model"
	"github.com/rpl/rpl-web/internal/repository"
	"github.com/rpl/rpl-web/internal/service"
)

// AuthHandler menangani registrasi, login, dan profil.
type AuthHandler struct {
	auth        *service.AuthService
	users       *repository.UserRepository
	pendaftaran *service.PendaftaranService
	secure      bool
}

// NewAuthHandler membuat AuthHandler.
func NewAuthHandler(authSvc *service.AuthService, users *repository.UserRepository, pendaftaran *service.PendaftaranService, secure bool) *AuthHandler {
	return &AuthHandler{auth: authSvc, users: users, pendaftaran: pendaftaran, secure: secure}
}

// Register membuat akun mahasiswa.
func (h *AuthHandler) Register(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "payload tidak valid")
		return
	}
	user, err := h.auth.Register(c.Request.Context(), req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": user})
}

// Login menerbitkan token JWT.
func (h *AuthHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "payload tidak valid")
		return
	}
	res, err := h.auth.Login(c.Request.Context(), req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("token", res.Token, int((24 * time.Hour).Seconds()), "/", "", h.secure, true)
	c.JSON(http.StatusOK, res)
}

// Logout menghapus cookie token.
func (h *AuthHandler) Logout(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("token", "", -1, "/", "", h.secure, true)
	c.JSON(http.StatusOK, gin.H{"message": "logout berhasil"})
}

// Me mengembalikan profil dan permission efektif pengguna.
func (h *AuthHandler) Me(c *gin.Context) {
	p := Principal(c)
	user, err := h.users.GetByID(c.Request.Context(), p.UserID)
	if err != nil {
		respondError(c, err)
		return
	}
	perms := make([]string, 0, len(p.Permissions))
	for code := range p.Permissions {
		perms = append(perms, code)
	}
	user.ProgramStudi = p.ProdiCode
	c.JSON(http.StatusOK, gin.H{
		"user":        user,
		"role":        p.Role,
		"prodi":       p.ProdiCode,
		"permissions": perms,
	})
}

// ProgramStudi mengembalikan daftar prodi.
func (h *AuthHandler) ProgramStudi(c *gin.Context) {
	list, err := h.pendaftaran.ProgramStudi(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}
