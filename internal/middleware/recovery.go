package middleware

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"
)

// RecoveryMiddleware recovers from panics and returns a 500 error
func RecoveryMiddleware() func(http.Handler) http.Handler {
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

// LoggingMiddleware logs request information
func LoggingMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log.Printf(
				"%s %s %s %s",
				r.Method,
				r.URL.Path,
				r.RemoteAddr,
				r.UserAgent(),
			)
			next.ServeHTTP(w, r)
		})
	}
}

// TracingMiddleware adds tracing information to requests
func TracingMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// In a production app, would set up distributed tracing
			// with OpenTelemetry, etc.
			next.ServeHTTP(w, r)
		})
	}
}

// ValidationMiddleware validates request data
func ValidationMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// In a production app, would use a validation library
			// or Gin's built-in binding
			next.ServeHTTP(w, r)
		})
	}
}

// ContextMiddleware adds request context information
func ContextMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			ctx = context.WithValue(ctx, "request_id", r.Header.Get("X-Request-ID"))
			ctx = context.WithValue(ctx, "start_time", time.Now())
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// context key type
type contextKey string

const (
	requestIDKey contextKey = "request_id"
	startTimeKey contextKey = "start_time"
)

// GetRequestID returns the request ID from context
func GetRequestID(r *http.Request) string {
	if id, ok := r.Context().Value(requestIDKey).(string); ok {
		return id
	}
	return ""
}

// GetStartTime returns the request start time from context
func GetStartTime(r *http.Request) time.Time {
	if t, ok := r.Context().Value(startTimeKey).(time.Time); ok {
		return t
	}
	return time.Now()
}

// SetRequestID sets the request ID in context
func SetRequestID(r *http.Request, id string) *http.Request {
	ctx := r.Context()
	ctx = context.WithValue(ctx, requestIDKey, id)
	return r.WithContext(ctx)
}

// WithTimeout adds timeout context to requests
func WithTimeout(timeout time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()

			r = r.WithContext(ctx)

			// Handle context cancellation
			done := make(chan struct{})
			go func() {
				next.ServeHTTP(w, r)
				close(done)
			}()

			select {
			case <-ctx.Done():
				http.Error(w, "Request timed out", http.StatusRequestTimeout)
			case <-done:
			}
		}
	}
}
