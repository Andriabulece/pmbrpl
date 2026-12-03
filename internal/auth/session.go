package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/sessions"
	"github.com/rpl/rpl-web/internal/config"
	"github.com/rpl/rpl-web/internal/database"
)

// Store is the session store
var Store *sessions.CookieStore

// InitStore initializes the session store
func InitStore(cfg *config.Config) {
	// Generate a secure random key if not provided
	secretKey := cfg.Session.Secret
	if secretKey == "change-this-to-a-32-char-secret" || len(secretKey) < 32 {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			log.Fatalf("Failed to generate session secret: %v", err)
		}
		secretKey = base64.StdEncoding.EncodeToString(b)
	}

	Store = sessions.NewCookieStore([]byte(secretKey))
	Store.Options = &sessions.Options{
		Path:     "/",
		Domain:   cfg.Session.CookieDomain,
		HttpOnly: true,
		Secure:   false, // Set to true when using HTTPS in production
		SameSite: http.SameSiteLaxMode,
		MaxAge:   cfg.Session.MaxAge,
		Store:    database.DB{}, // Will be set later if needed
	}

	log.Println("Session store initialized")
}

// GenerateSessionID generates a new session ID
func GenerateSessionID() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(b)
}

// Session contains session data
type Session struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Role      string `json:"role"`
	ExpiresAt time.Time `json:"expires_at"`
}

// SessionStore defines the interface for session operations
type SessionStore interface {
	Get(r *http.Request, name string) (*sessions.Session, error)
	Save(r *http.ResponseWriter, w *http.Request, session *sessions.Session) error
}

// Authenticator defines the interface for authentication operations
type Authenticator interface {
	Login(w http.ResponseWriter, r *http.Request, username, role string) error
	Logout(w http.ResponseWriter, r *http.Request) error
	CurrentUser(r *http.Request) (*Session, error)
	IsAuthenticated(r *http.Request) bool
}

// SessionMiddlewareOptions options for session middleware
type SessionMiddlewareOptions struct {
	SessionName string
	KeyPrefix   string
}

// NewSessionMiddleware creates a session middleware
func NewSessionMiddleware(opts *SessionMiddlewareOptions) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session, err := Store.Get(r, opts.SessionName)
			if err != nil {
				http.Error(w, "failed to get session", http.StatusInternalServerError)
				return
			}

			// Make session available in context
			ctx := context.WithValue(r.Context(), "session", session)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
}

// AttachSessionToContext attaches session data to context
func AttachSessionToContext(r *http.Request, key, value string) *http.Request {
	ctx := r.Context()
	ctx = context.WithValue(ctx, key, value)
	return r.WithContext(ctx)
}

// GetSessionFromContext retrieves session from request context
func GetSessionFromContext(r *http.Request) *sessions.Session {
	if session, ok := r.Context().Value("session").(*sessions.Session); ok {
		return session
	}
	return nil
}

// SessionData represents session data that can be stored
type SessionData map[string]interface{}

// String returns the session data as a string
func (s SessionData) String() string {
	b, _ := json.Marshal(s)
	return string(b)
}

// FromJSON parses JSON into session data
func (s *SessionData) FromJSON(data string) error {
	return json.Unmarshal([]byte(data), s)
}

// ToJSON converts session data to JSON
func (s SessionData) ToJSON() (string, error) {
	b, err := json.Marshal(s)
	return string(b), err
}

// SessionManager handles session lifecycle
type SessionManager struct {
	store *sessions.CookieStore
	db    database.DB
}

// NewSessionManager creates a new session manager
func NewSessionManager(s *sessions.CookieStore, db database.DB) *SessionManager {
	return &SessionManager{store: s, db: db}
}

// Create creates a new session for a user
func (sm *SessionManager) Create(ctx context.Context, username, role string) (*http.Cookie, error) {
	session, err := sm.store.Get(ctx, "rpl_session")
	if err != nil {
		return nil, fmt.Errorf("getting session: %w", err)
	}

	session.Values["username"] = username
	session.Values["role"] = role
	session.Values["created_at"] = time.Now().UTC()
	session.Values["expires_at"] = time.Now().UTC().Add(time.Hour * 24)

	if err := session.Save(ctx, http.ResponseWriter{}); err != nil {
		return nil, fmt.Errorf("saving session: %w", err)
	}

	// Create cookie
	cookie := &http.Cookie{
		Name:     "rpl_session",
		Value:    session.ID,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400,
	}

	return cookie, nil
}

// Retrieve retrieves session data from a request
func (sm *SessionManager) Retrieve(r *http.Request) (string, string, error) {
	session, err := sm.store.Get(r, "rpl_session")
	if err != nil {
		return "", "", fmt.Errorf("getting session: %w", err)
	}

	username, ok := session.Values["username"].(string)
	if !ok {
		return "", "", fmt.Errorf("username not found in session")
	}

	role, ok := session.Values["role"].(string)
	if !ok {
		return "", "", fmt.Errorf("role not found in session")
	}

	return username, role, nil
}

// Invalidate invalidates the current session
func (sm *SessionManager) Invalidate(w http.ResponseWriter, r *http.Request) error {
	session, err := sm.store.Get(r, "rpl_session")
	if err != nil {
		return fmt.Errorf("getting session: %w", err)
	}

	session.Values["invalidated_at"] = time.Now().UTC()
	session.Options.MaxAge = -1

	if err := session.Save(r, http.Request{}); err != nil {
		return fmt.Errorf("saving session: %w", err)
	}

	cookie := &http.Cookie{
		Name:   "rpl_session",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	}

	http.SetCookie(w, cookie)
	return nil
}
