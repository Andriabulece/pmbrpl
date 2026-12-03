package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rpl/rpl-web/internal/config"
	"github.com/rpl/rpl-web/internal/database"
	"github.com/rpl/rpl-web/internal/handler"
	"github.com/rpl/rpl-web/internal/middleware"
	"github.com/rpl/rpl-web/internal/repository"
	"github.com/rpl/rpl-web/internal/service"
	_ "github.com/go-sql-driver/mysql"
)

// @title RPL Web Application API
// @version 1.0
// @description Role-based Permission Layer web application
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.example.com/support
// @contact.email support@example.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0

// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.ApiKey BearerAuth
// @in header
// @name Authorization
func main() {
	// Initialize logger
	log.Println("Starting RPL Web Application...")

	// Load configuration
	cfg := config.LoadConfig()

	// Open database connection
	db, err := database.NewDB(&database.Config{
		Host:         cfg.Database.Host,
		Port:         cfg.Database.Port,
		Username:     cfg.Database.Username,
		Password:     cfg.Database.Password,
		DBName:       cfg.Database.DBName,
		MaxOpenConns: cfg.Database.MaxOpenConns,
		MaxIdleConns: cfg.Database.MaxIdleConns,
		ConnMaxLifetime: 5 * time.Minute,
		ConnMaxIdleTime: 1 * time.Minute,
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := database.Migrate("mysql://" + cfg.Database.Username + ":" + cfg.Database.Password + "@tcp(" + cfg.Database.Host + ":" + cfg.Database.Port + "/" + cfg.Database.DBName + "?parseTime=true"); err != nil {
		log.Printf("Warning: migration failed: %v", err)
	}

	// Seed default data
	if err := service.SeedDefaultData(); err != nil {
		log.Printf("Warning: seeding default data failed: %v", err)
	}

	// Initialize router
	r := gin.New()

	// Use gin recovery middleware
	r.Use(gin.Recovery())

	// Add custom middleware
	r.Use(middleware.RequestLogger())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORSMiddleware())

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	roleRepo := repository.NewRoleRepository(db)

	// Initialize services
	userService := service.NewUserService(userRepo, roleRepo, service.AuthService{})

	// Initialize handlers
	authHandler := handler.NewAuthHandler(service.AuthService{})
	userHandler := handler.NewUserHandler(userService, userRepo, roleRepo)
	dashboardHandler := handler.NewDashboardHandler(userService)

	// API routes
	api := r.Group("/api/v1")
	{
		// Auth routes (no authentication required)
		api.POST("/login", authHandler.Login)
		api.POST("/logout", authHandler.Logout)
		api.POST("/me", authHandler.Me)
		api.POST("/refresh-token", authHandler.RefreshToken)
		api.POST("/validate-token", authHandler.ValidateToken)

		// User routes (require authentication)
		users := api.Group("/users")
		users.Use(middleware.AuthenticationRequired())
		{
			users.POST("", userHandler.CreateUser)
			users.GET("/:id", userHandler.GetUser)
			users.GET("/username/:username", userHandler.GetUserByUsername)
			users.PUT("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeleteUser)
			users.POST("/:id/soft-delete", userHandler.SoftDeleteUser)
			users.GET("", userHandler.ListUsers)
			users.POST("/:id/change-password", userHandler.ChangePassword)
			users.GET("/:id/effective-role", userHandler.GetEffectiveRole)
			users.POST("/:id/has-permission", userHandler.HasPermission)
			users.POST("/:id/has-any-permission", userHandler.HasAnyPermission)
			users.POST("/:id/has-all-permissions", userHandler.HasAllPermissions)
		}

		// Dashboard routes (require authentication and appropriate role)
		dashboard := api.Group("/dashboard")
		dashboard.Use(middleware.RoleBasedMiddleware("admin", ""))
		{
			dashboard.GET("/profile", dashboardHandler.Profile)
			dashboard.GET("/dashboard", dashboardHandler.Dashboard)
			dashboard.GET("/has-dashboard-access", dashboardHandler.HasDashboardAccess)
			dashboard.GET("/program-info", dashboardHandler.GetProgramInfo)
			dashboard.GET("/user-activity-history/:user_id", dashboardHandler.GetUserActivityHistory)
			dashboard.GET("/search-users", dashboardHandler.SearchUsers)
			dashboard.GET("/role-hierarchy", dashboardHandler.GetRoleHierarchy)
			dashboard.GET("/role-path/:role_code", dashboardHandler.GetRolePath)
			dashboard.GET("/role-siblings/:role_code", dashboardHandler.GetRoleSiblings)
			dashboard.GET("/role-cousins/:role_code", dashboardHandler.GetRoleCousins)
			dashboard.GET("/role-parent/:role_code", dashboardHandler.GetRoleParent)
			dashboard.GET("/role-level/:role_code", dashboardHandler.GetRoleLevel)
			dashboard.POST("/bulk-authorize", dashboardHandler.BulkAuthorize)
			dashboard.GET("/effective-permissions/:user_id", dashboardHandler.GetEffectivePermissions)
			dashboard.POST("/has-any-required-permission", dashboardHandler.HasAnyRequiredPermission)
			dashboard.POST("/has-all-required-permissions", dashboardHandler.HasAllRequiredPermissions)
		}
	}

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	// Server setup
	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: r,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Server starting on port %s", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server shutdown failed: %v", err)
	}
	log.Println("Server exiting")

	// Close database connection
	db.Close()
}