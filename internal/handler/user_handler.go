package handler

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rpl/rpl-web/internal/repository"
)

// UserHandler menangani data akun pengguna untuk halaman admin.
type UserHandler struct {
	users *repository.UserRepository
}

// NewUserHandler membuat handler user.
func NewUserHandler(users *repository.UserRepository) *UserHandler {
	return &UserHandler{users: users}
}

// List mengembalikan daftar pengguna (read-only, tanpa password hash).
func (h *UserHandler) List(c *gin.Context) {
	rows, err := h.users.ListUsers(c.Request.Context())
	if err != nil {
		log.Printf("daftar user gagal: %v", err)
		abort(c, http.StatusInternalServerError, "gagal memuat daftar pengguna")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows})
}
