package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds all application configuration. Every value is read from the
// environment so credentials never live in source code.
type Config struct {
	ServerPort  string
	ServerMode  string
	Database    Database
	JWTSecret   string
	JWTExpHours int
	UploadDir   string
	MaxUploadMB int64
}

// Database holds MySQL connection settings.
type Database struct {
	Host         string
	Port         string
	User         string
	Password     string
	Name         string
	MaxOpenConns int
	MaxIdleConns int
}

// DSN builds the MySQL connection string.
func (d Database) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&loc=Local&multiStatements=false",
		d.User, d.Password, d.Host, d.Port, d.Name)
}

// Load reads configuration from the environment. When a .env file exists in
// the working directory it is loaded first without overriding real env vars.
func Load() (*Config, error) {
	loadDotEnv(".env")

	cfg := &Config{
		ServerPort:  env("SERVER_PORT", "8080"),
		ServerMode:  env("SERVER_MODE", "debug"),
		JWTSecret:   env("JWT_SECRET", ""),
		JWTExpHours: envInt("JWT_EXP_HOURS", 24),
		UploadDir:   env("UPLOAD_DIR", "./storage/berkas"),
		MaxUploadMB: int64(envInt("MAX_UPLOAD_MB", 5)),
		Database: Database{
			Host:         env("DB_HOST", "127.0.0.1"),
			Port:         env("DB_PORT", "3306"),
			User:         env("DB_USER", "root"),
			Password:     env("DB_PASSWORD", ""),
			Name:         env("DB_NAME", "pmbrpl"),
			MaxOpenConns: envInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns: envInt("DB_MAX_IDLE_CONNS", 10),
		},
	}

	if cfg.ServerMode == "release" {
		if cfg.JWTSecret == "" {
			return nil, fmt.Errorf("JWT_SECRET wajib diisi pada mode release")
		}
		if len(cfg.JWTSecret) < 32 {
			return nil, fmt.Errorf("JWT_SECRET minimal 32 karakter")
		}
	}
	if cfg.JWTSecret == "" {
		// Development-only fallback. Never use in production.
		cfg.JWTSecret = "dev-only-secret-change-me-please-32"
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

// loadDotEnv parses a simple KEY=VALUE file. Existing environment variables
// always win over values from the file.
func loadDotEnv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
}
