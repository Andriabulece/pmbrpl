package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/rpl/rpl-web/internal/config"
	"github.com/rpl/rpl-web/internal/database"
	"github.com/rpl/rpl-web/internal/handler"
	"github.com/rpl/rpl-web/internal/repository"
	"github.com/rpl/rpl-web/internal/service"
	"github.com/rpl/rpl-web/internal/storage"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("konfigurasi tidak valid: %v", err)
	}

	db, err := database.Connect(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("koneksi database gagal: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(ctx, db); err != nil {
		log.Fatalf("migrasi database gagal: %v", err)
	}
	if err := database.SeedSuperAdmin(ctx, db); err != nil {
		log.Fatalf("seed superadmin gagal: %v", err)
	}

	files, err := storage.NewLocal(cfg.UploadDir, cfg.MaxUploadMB)
	if err != nil {
		log.Fatalf("penyimpanan berkas gagal disiapkan: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	pendaftaranRepo := repository.NewPendaftaranRepository(db)

	authService := service.NewAuthService(userRepo, cfg.JWTSecret, time.Duration(cfg.JWTExpHours)*time.Hour)
	pendaftaranService := service.NewPendaftaranService(pendaftaranRepo, userRepo, files)

	authHandler := handler.NewAuthHandler(authService, userRepo, pendaftaranService, cfg.ServerMode == "release")
	pendaftaranHandler := handler.NewPendaftaranHandler(pendaftaranService, userRepo)
	router := handler.NewRouter(cfg, authHandler, pendaftaranHandler, userRepo)

	srv := &http.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
	}

	go func() {
		log.Printf("server berjalan di port %s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server berhenti: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("mematikan server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown gagal: %v", err)
	}
	log.Println("server berhenti dengan rapi")
}
