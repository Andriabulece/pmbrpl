package main

import (
	"database/sql"
	"gin-middleware"
	"time"

	"github.com/rpl/rpl-web/internal/config"
	"github.com/rpl/rpl-web/internal/database"
	"github.com/rpl/rpl-web/internal/handler"
	"github.com/rpl/rpl-web/internal/middleware"
	"github.com/rpl/rpl-web/internal/repository"
	"github.com/rpl/rpl-web/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/wire"
)

//go:build wireinject
// +build wireinject

// InitializeApp initializes the application with dependencies using wire
func InitializeApp() (*gin.Engine, func(), error) {
	var a *authHandler
	var u *userHandler
	var d *dashboardHandler
	var s *service.UserService
	var srv *service.AuthService

	wire.Build(
		// Configuration
		config.LoadConfig,

		// Database
		database.NewDB,

		// Repositories
		repository.NewUserRepository,
		repository.NewRoleRepository,

		// Services
		service.NewUserService,
		service.NewAuthService,

		// Handlers
		handler.NewAuthHandler,
		handler.NewUserHandler,
		handler.NewDashboardHandler,

		// Wire the handlers to their services
		wire.Bind(new(*handler.AuthHandler), new(*service.AuthService)),
		wire.Bind(new(*handler.UserHandler), new(*service.UserService)),
		wire.Bind(new(*handler.DashboardHandler), new(*service.UserService)),

		// Initialize Gin router
		wire.Provide(gin.New),

		// Connect router to handlers
		wire.Method(InitializeApp),
	)

	return InitializeApp()
}
