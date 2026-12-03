package middleware

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// InitLogger initializes the zerolog logger
func InitLogger() {
	zerolog.SetGlobalLevel(zerolog.InfoLevel)

	// Configure output based on environment
	env := os.Getenv("SERVER_MODE")
	if env == "release" || env == "production" {
		zerolog.SetGlobalLevel(zerolog.WarnLevel)
	}

	// Set timestamp format
	zerolog.TimeFieldFormat = "2006-01-02T15:04:05Z"
	zerolog.TimestampFieldName = "timestamp"
	zerolog.LevelFieldName = "level"
	zerolog.MessageFieldName = "message"

	// Replace global logger with custom output
	log.Logger = log.Output(zerolog.ConsoleWriter{
		Out:        os.Stderr,
		TimeFormat: "15:04:05",
	})
}

// RequestLogger is a middleware that logs HTTP requests
func RequestLogger() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Create a response writer wrapper to capture status code
			rw := &responseWriter{writer: w, statusCode: http.StatusOK}

			next.ServeHTTP(rw, r)

			duration := time.Since(start)

			log.Printf(
				"%s %s %d %s %v",
				r.Method,
				r.URL.Path,
				rw.statusCode,
				r.UserAgent,
				duration,
			)
		})
	}
}

// responseWriter captures the HTTP status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// InitZerologLogger initializes zerolog with proper configuration
func InitZerologLogger() {
	zerolog.SetGlobalLevel(zerolog.InfoLevel)

	// Output to stderr with colored format
	zerolog.SetLogger(zerolog.ConsoleWriter{
		Out:        os.Stderr,
		TimeFormat: "15:04:05",
		NoColor:    false,
	})
}

// LogPanic recovers from panics and logs them
func LogPanic() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					log.Printf("Panic recovered: %v", rec)
					http.Error(w, "Internal server error", http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// SecurityHeaders adds security headers to HTTP responses
func SecurityHeaders() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("X-XSS-Protection", "0")
			w.Header().Set("Content-Security-Policy", "default-src 'self'")
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
			next.ServeHTTP(w, r)
		})
	}
}

// CORSMiddleware adds CORS headers
func CORSMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
			w.Header().Set("Access-Control-Max-Age", "86400")

			// Handle preflight requests
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RateLimitMiddleware is a simple rate limiter middleware
func RateLimitMiddleware(limit int, window time.Duration) func(http.Handler) http.Handler {
	// In a production app, use a proper rate limiter like golang.org/x/time/rate
	// This is a placeholder
	return func(next http.Handler) http.Handler {
		return next
	}
}

// AuthenticationRequired is a shortcut for auth middleware
func AuthenticationRequired() func(http.Handler) http.Handler {
	return auth.NewSessionMiddleware(&auth.SessionMiddlewareOptions{
		SessionName: "rpl_session",
		KeyPrefix:   "",
	})
}

// RBACRequired creates RBAC middleware with specified requirements
func RBACRequired(requiredRole, requiredPermission string) func(http.Handler) http.Handler {
	return rbac.RoleBasedMiddleware(requiredRole, requiredPermission)
}
