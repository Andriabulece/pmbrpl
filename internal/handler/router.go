package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rpl/rpl-web/internal/config"
	"github.com/rpl/rpl-web/internal/rbac"
	"github.com/rpl/rpl-web/internal/repository"
)

// NewRouter merangkai seluruh route API.
func NewRouter(cfg *config.Config, auth *AuthHandler, pendaftaran *PendaftaranHandler, users *repository.UserRepository) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	userHandler := NewUserHandler(users)

	api := router.Group("/api/v1")

	api.POST("/auth/register", auth.Register)
	api.POST("/auth/login", auth.Login)

	protected := api.Group("")
	protected.Use(AuthRequired(cfg.JWTSecret, users))
	{
		protected.POST("/auth/logout", auth.Logout)
		protected.GET("/auth/me", auth.Me)
		protected.GET("/program-studi", auth.ProgramStudi)

		// Manajemen pengguna (read-only) untuk admin.
		protected.GET("/users",
			RequirePermission(rbac.PermUserManage), userHandler.List)

		// Data pendaftaran milik sendiri.
		protected.GET("/me/pendaftaran", pendaftaran.GetOwn)
		protected.POST("/me/pendaftaran", pendaftaran.SaveOwn)
		protected.POST("/me/pendaftaran/submit", pendaftaran.Submit)
		protected.POST("/me/pengalaman", pendaftaran.AddPengalaman)
		protected.DELETE("/me/pengalaman/:id", pendaftaran.DeletePengalaman)

		// Daftar dan detail untuk verifikator/dosen/prodi.
		protected.GET("/pendaftaran", pendaftaran.List)
		protected.GET("/pendaftaran/:id", pendaftaran.Detail)

		protected.PATCH("/pendaftaran/:id/status",
			RequirePermission(rbac.PermPendaftaranReview), pendaftaran.Review)

		protected.GET("/pendaftaran/:id/assesmen", pendaftaran.ListAssesmen)
		protected.POST("/pendaftaran/:id/assesmen",
			RequirePermission(rbac.PermAssesmenCreate), pendaftaran.AddAssesmen)

		protected.GET("/pendaftaran/:id/pengalaman", pendaftaran.ListPengalaman)

		protected.GET("/pendaftaran/:id/berkas", pendaftaran.BerkasList)
		protected.POST("/pendaftaran/:id/berkas",
			RequirePermission(rbac.PermBerkasUpload), pendaftaran.BerkasUpload)

		protected.GET("/berkas/:id/download", pendaftaran.BerkasDownload)
		protected.PATCH("/berkas/:id/verify", pendaftaran.BerkasVerify)
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	return router
}
