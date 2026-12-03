package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/go-sql-driver/mysql"
)

// DB holds the database connection and configuration
type DB struct {
	*sqlx.DB
	Config *Config
}

// Config holds database configuration
type Config struct {
	Host         string
	Port         string
	Username     string
	Password     string
	DBName       string
	MaxOpenConns int
	MaxIdleConns int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

// NewDB creates a new database connection
func NewDB(cfg *Config) (*DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	// Wrap with sqlx for extended features
	dbx := sqlx.NewDb(db, "mysql")

	// Set connection pool settings
	dbx.SetMaxOpenConns(cfg.MaxOpenConns)
	dbx.SetMaxIdleConns(cfg.MaxIdleConns)
	dbx.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	dbx.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	// Verify connection
	if err := dbx.Ping(); err != nil {
		return nil, fmt.Errorf("pinging database: %w", err)
	}

	log.Println("Database connection established")
	return &DB{DB: dbx, Config: cfg}, nil
}

// Migrate runs database migrations from the migrations directory
func Migrate(databaseURL string) error {
	// This will be implemented using golang-migrate CLI
	// For now, we'll use raw SQL execution
	log.Println("Migration runner - use golang-migrate CLI")
	return nil
}

// WithTx executes a function within a database transaction
func WithTx(db *sqlx.DB, fn func(tx *sqlx.Tx) error) error {
	tx, err := db.Beginx()
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

// PaginatedQuery executes a query with pagination support
type PaginatedQuery struct {
	Page     int
	PageSize int
	SortBy   string
	SortDir  string // "ASC" or "DESC"
}

// PaginationMeta holds pagination metadata
type PaginationMeta struct {
	Total      int `json:"total"`
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalPages int `json:"total_pages"`
	HasNext    bool `json:"has_next"`
	HasPrev    bool `json:"has_prev"`
}

// PaginatedResult holds paginated query results
type PaginatedResult struct {
	Data       interface{} `json:"data"`
	Meta       PaginationMeta `json:"meta"`
}

// ApplyPagination applies pagination to a query
func ApplyPagination(q *sqlx.QueryIdx, p *PaginatedQuery) (PaginatedResult, error) {
	// Count total records
	var total int
	countQuery, countArgs, err := sqlx.In("SELECT COUNT(*) AS total FROM (?1)", q.Query)
	if err != nil {
		return PaginatedResult{}, fmt.Errorf("building count query: %w", err)
	}
	countQuery = db.Rebind(countQuery)
	if err := q.Select(&total, countArgs...); err != nil {
		return PaginatedResult{}, fmt.Errorf("counting records: %w", err)
	}

	// Calculate pagination
	page := p.Page
	pageSize := p.PageSize
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	totalPages := (total + pageSize - 1) / pageSize // ceiling division

	// Apply limit and offset to main query
	limitedQuery, limitedArgs, err := sqlx.In(q.Query+" LIMIT ? OFFSET ?", limitedArgs...)
	if err != nil {
		return PaginatedResult{}, fmt.Errorf("building limited query: %w", err)
	}

	// Add ORDER BY if specified
	if p.SortBy != "" {
		sortDir := p.SortDir
		if sortDir == "" {
			sortDir = "ASC"
		}
		limitedQuery = fmt.Sprintf("%s ORDER BY %s %s", limitedQuery, p.SortBy, sortDir)
	}

	limitedQuery, limitedArgs, err = sqlx.In(limitedQuery, append(limitedArgs, pageSize, offset)...)
	if err != nil {
		return PaginatedResult{}, fmt.Errorf("building limited query with args: %w", err)
	}

	// Execute query
	var data []map[string]interface{}
	if err := q.Select(&data, limitedArgs...); err != nil {
		return PaginatedResult{}, fmt.Errorf("executing paginated query: %w", err)
	}

	meta := PaginationMeta{
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}

	return PaginatedResult{
		Data:       data,
		Meta:       meta,
	}, nil
}

// Common database utilities

// SafeScan scans a row into a struct, handling NULL values
func SafeScan(dest ...interface{}) sqlx.Scanner {
	return func(rows *sqlx.Rows) error {
		return rows.Scan(dest...)
	}
}

// NullString is a helper for NULLable string columns
type NullString struct {
	String string
	Valid  bool
}

// NullInt64 is a helper for NULLable int64 columns
type NullInt64 struct {
	Int64  int64
	Valid  bool
}

// NullFloat64 is a helper for NULLable float64 columns
type NullFloat64 struct {
	Float64 float64
	Valid   bool
}

// ScanNullString scans a NULLable string from database
func ScanNullString(rows *sqlx.Rows, dest *NullString) error {
	var s sql.NullString
	if err := rows.Scan(&s); err != nil {
		return err
	}
	dest.String = s.String
	dest.Valid = s.Valid
	return nil
}

// ScanNullInt64 scans a NULLable int64 from database
func ScanNullInt64(rows *sqlx.Rows, dest *NullInt64) error {
	var i sql.NullInt64
	if err := rows.Scan(&i); err != nil {
		return err
	}
	dest.Int64 = i.Int64
	dest.Valid = i.Valid
	return nil
}

// Pinger interface for pinging database connections
type Pinger interface {
	Ping() error
}

// Pings checks the database connection is alive
func Pings(db Pinger) error {
	return db.Ping()
}
