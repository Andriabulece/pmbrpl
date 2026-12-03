package config

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/kelseyhightower/envy"
)

// Config holds all application configuration
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Session  SessionConfig
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Port         string        `json:"port" env:"SERVER_PORT"`
	Mode         string        `json:"mode" env:"SERVER_MODE"`
	ReadTimeout  time.Duration `json:"read_timeout" env:"READ_TIMEOUT"`
	WriteTimeout time.Duration `json:"write_timeout" env:"WRITE_TIMEOUT"`
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Host         string `json:"host" env:"DB_HOST"`
	Port         string `json:"port" env:"DB_PORT"`
	Username     string `json:"username" env:"DB_USER"`
	Password     string `json:"password" env:"DB_PASSWORD"`
	DBName       string `json:"db_name" env:"DB_NAME"`
	MaxOpenConns int    `json:"max_open_conns" env:"DB_MAX_OPEN_CONNS" default:"25"`
	MaxIdleConns int    `json:"max_idle_conns" env:"DB_MAX_IDLE_CONNS" default:"10"`
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	Secret       string `json:"secret" env:"JWT_SECRET"`
	Expiration   int    `json:"expiration" env:"JWT_EXPIRATION_HOURS" default:"24"`
	RefreshDays  int    `json:"refresh_days" env:"JWT_REFRESH_DAYS" default:"7"`
}

// SessionConfig holds session configuration
type SessionConfig struct {
	Secret       string `json:"secret" env:"SESSION_SECRET"`
	MaxAge       int    `json:"max_age" env:"SESSION_MAX_AGE" default:"86400"`
	CookieDomain string `json:"cookie_domain" env:"COOKIE_DOMAIN" default:""`
	CookieName   string `json:"cookie_name" env:"COOKIE_NAME" default:"rpl_session"`
}

// DefaultConfig returns a config with default values
func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port:         "8080",
			Mode:         "debug",
			ReadTimeout:  60 * time.Second,
			WriteTimeout: 60 * time.Second,
		},
		Database: DatabaseConfig{
			Host:         "localhost",
			Port:         "3306",
			Username:     "root",
			Password:     "",
			DBName:       "rpl_db",
			MaxOpenConns: 25,
			MaxIdleConns: 10,
		},
		Session: SessionConfig{
			Secret:   "change-this-to-a-32-char-secret",
			MaxAge:   86400,
			CookieName: "rpl_session",
		},
	}
}

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	cfg := DefaultConfig()

	// Load database config
	if dbHost, exists := os.LookupEnv("DB_HOST"); exists {
		cfg.Database.Host = dbHost
	}
	if dbPort, exists := os.LookupEnv("DB_PORT"); exists {
		cfg.Database.Port = dbPort
	}
	if dbUser, exists := os.LookupEnv("DB_USER"); exists {
		cfg.Database.Username = dbUser
	}
	if dbPass, exists := os.LookupEnv("DB_PASSWORD"); exists {
		cfg.Database.Password = dbPass
	}
	if dbName, exists := os.LookupEnv("DB_NAME"); exists {
		cfg.Database.DBName = dbName
	}
	if maxOpen, exists := os.LookupEnv("DB_MAX_OPEN_CONNS"); exists {
		fmt.Sscanf(maxOpen, "%d", &cfg.Database.MaxOpenConns)
	}
	if maxIdle, exists := os.LookupEnv("DB_MAX_IDLE_CONNS"); exists {
		fmt.Sscanf(maxIdle, "%d", &cfg.Database.MaxIdleConns)
	}

	// Load session config
	if sessionSecret, exists := os.LookupEnv("SESSION_SECRET"); exists {
		cfg.Session.Secret = sessionSecret
	}
	if sessionMaxAge, exists := os.LookupEnv("SESSION_MAX_AGE"); exists {
		fmt.Sscanf(sessionMaxAge, "%d", &cfg.Session.MaxAge)
	}

	return cfg
}

// OpenDB opens a database connection using the config
func OpenDB(cfg *DatabaseConfig) (*sqlx.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)

	db, err := sqlx.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(1 * time.Minute)

	// Verify connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("pinging database: %w", err)
	}

	log.Println("Database connection established")
	return db, nil
}

// ToMap converts config to map for JSON serialization
func (c *Config) ToMap() map[string]interface{} {
	m := map[string]interface{}{
		"server": map[string]interface{}{
			"port":        c.Server.Port,
			"mode":        c.Server.Mode,
			"read_timeout": c.Server.ReadTimeout.Seconds(),
			"write_timeout": c.Server.WriteTimeout.Seconds(),
		},
		"database": map[string]interface{}{
			"host":         c.Database.Host,
			"port":         c.Database.Port,
			"username":     c.Database.Username,
			"db_name":      c.Database.DBName,
			"max_open_conns": c.Database.MaxOpenConns,
			"max_idle_conns": c.Database.MaxIdleConns,
		},
		"session": map[string]interface{}{
			"cookie_name": c.Session.CookieName,
			"max_age":     c.Session.MaxAge,
		},
	}
	return m
}

// WriteEnv writes config to .env file
func (c *Config) WriteEnv(path string) error {
	// Simple env file writer
	lines := []string{
		fmt.Sprintf("SERVER_PORT=%s", c.Server.Port),
		fmt.Sprintf("SERVER_MODE=%s", c.Server.Mode),
		fmt.Sprintf("DB_HOST=%s", c.Database.Host),
		fmt.Sprintf("DB_PORT=%s", c.Database.Port),
		fmt.Sprintf("DB_USER=%s", c.Database.Username),
		fmt.Sprintf("DB_PASSWORD=%s", c.Database.Password),
		fmt.Sprintf("DB_NAME=%s", c.Database.DBName),
		fmt.Sprintf("DB_MAX_OPEN_CONNS=%d", c.Database.MaxOpenConns),
		fmt.Sprintf("DB_MAX_IDLE_CONNS=%d", c.Database.MaxIdleConns),
		fmt.Sprintf("SESSION_SECRET=%s", c.Session.Secret),
		fmt.Sprintf("SESSION_MAX_AGE=%d", c.Session.MaxAge),
		fmt.Sprintf("COOKIE_NAME=%s", c.Session.CookieName),
	}

	return os.WriteFile(path, []byte(join(lines, "\n")), 0644)
}

func join(ss []string, sep string) string {
	if len(ss) == 0 {
		return ""
	}
	result := ss[0]
	for _, s := range ss[1:] {
		result += sep + s
	}
	return result
}

var ErrConfigNotFound = fmt.Errorf("configuration not found")
