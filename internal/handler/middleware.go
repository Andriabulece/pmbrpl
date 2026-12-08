package handler

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/rpl/rpl-web/internal/auth"
	"github.com/rpl/rpl-web/internal/model"
	"github.com/rpl/rpl-web/internal/rbac"
	"github.com/rpl/rpl-web/internal/repository"
	"github.com/rpl/rpl-web/internal/service"
)

const principalKey = "principal"

// AuthRequired memvalidasi token JWT lalu memuat principal dari database.
func AuthRequired(secret string, users *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := bearerToken(c)
		if raw == "" {
			abort(c, http.StatusUnauthorized, "token tidak ditemukan")
			return
		}
		claims, err := auth.ParseToken(secret, raw)
		if err != nil {
			abort(c, http.StatusUnauthorized, "token tidak valid")
			return
		}
		p, err := users.FindPrincipal(c.Request.Context(), claims.UserID)
		if err != nil {
			abort(c, http.StatusUnauthorized, "sesi pengguna tidak valid")
			return
		}
		c.Set(principalKey, p)
		c.Next()
	}
}

// RequirePermission menolak request tanpa permission global.
func RequirePermission(perm string) gin.HandlerFunc {
	return func(c *gin.Context) {
		p := Principal(c)
		if p == nil || !p.Can(perm) {
			abort(c, http.StatusForbidden, "akses ditolak")
			return
		}
		c.Next()
	}
}

// Principal mengambil principal dari context gin.
func Principal(c *gin.Context) *rbac.Principal {
	if v, ok := c.Get(principalKey); ok {
		if p, ok := v.(*rbac.Principal); ok {
			return p
		}
	}
	return nil
}

func bearerToken(c *gin.Context) string {
	header := c.GetHeader("Authorization")
	if strings.HasPrefix(header, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	}
	if token, err := c.Cookie("token"); err == nil {
		return token
	}
	return ""
}

func abort(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": message})
}

func respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		abort(c, http.StatusForbidden, err.Error())
	case errors.Is(err, service.ErrInvalid):
		abort(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrConflict):
		abort(c, http.StatusConflict, err.Error())
	case errors.Is(err, service.ErrWrongStatus):
		abort(c, http.StatusConflict, err.Error())
	case errors.Is(err, model.ErrNotFound):
		abort(c, http.StatusNotFound, err.Error())
	default:
		log.Printf("error internal pada %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		abort(c, http.StatusInternalServerError, "terjadi kesalahan internal")
	}
}
