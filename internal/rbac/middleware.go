package rbac

import (
	"net/http"

	"github.com/rpl/rpl-web/internal/auth"
)

// RBACMiddlewareOptions options for RBAC middleware
type RBACMiddlewareOptions struct {
	// RequiredPermission requires a specific permission
	RequiredPermission string
	// RequiredRole requires a role at or above this level
	RequiredRole string
	// AllowPublic allows access without authentication
	AllowPublic bool
	// ErrorHandler custom error handler
	ErrorHandler func(w http.ResponseWriter, r *http.Request, err error)
}

// DefaultErrorHandler is the default error handler for RBAC middleware
var DefaultErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
	http.Error(w, err.Error(), http.StatusForbidden)
}

// RBACMiddleware creates middleware for role-based access control
func RBACMiddleware(opts *RBACMiddlewareOptions) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get session from context
			session := auth.GetSessionFromContext(r)
			if session == nil {
				http.Error(w, "unauthorized - no session", http.StatusUnauthorized)
				return
			}

			// Get role from session
			roleCode, ok := session.Values["role"].(string)
			if !ok {
				http.Error(w, "role not found in session", http.StatusUnauthorized)
				return
			}

			// Check if public access is allowed
			if opts.AllowPublic {
				next.ServeHTTP(w, r)
				return
			}

			// Get the role from registry
			role, err := GetRole(roleCode)
			if err != nil {
				http.Error(w, "role not found", http.StatusForbidden)
				return
			}

			// Check required role if specified
			if opts.RequiredRole != "" {
				if !CanAccess(opts.RequiredRole, roleCode) {
					DefaultErrorHandler(w, r, fmt.Errorf("required role: %s, have: %s", opts.RequiredRole, roleCode))
					return
				}
			}

			// Check required permission if specified
			if opts.RequiredPermission != "" {
				if !role.HasPermission(opts.RequiredPermission) {
					DefaultErrorHandler(w, r, fmt.Errorf("required permission: %s", opts.RequiredPermission))
					return
				}
			}

			// Continue to next handler
			next.ServeHTTP(w, r)
		})
	}
}

// AuthMiddleware creates middleware for authentication check
func AuthMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session := auth.GetSessionFromContext(r)
			if session == nil {
				http.Error(w, "unauthorized - no session", http.StatusUnauthorized)
				return
			}

			// Check if session has valid user data
			_, ok := session.Values["username"]
			if !ok {
				http.Error(w, "unauthorized - no user in session", http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RoleBasedMiddleware creates middleware that combines auth and RBAC
func RoleBasedMiddleware(requiredRole, requiredPermission string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// First check authentication
			session := auth.GetSessionFromContext(r)
			if session == nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			// Get role from session
			roleCode, ok := session.Values["role"].(string)
			if !ok {
				http.Error(w, "role not found in session", http.StatusUnauthorized)
				return
			}

			// Check role hierarchy
			if requiredRole != "" && !CanAccess(requiredRole, roleCode) {
				http.Error(w, "insufficient role level", http.StatusForbidden)
				return
			}

			// Check permission
			role, err := GetRole(roleCode)
			if err != nil {
				http.Error(w, "role not found", http.StatusForbidden)
				return
			}

			if requiredPermission != "" && !role.HasPermission(requiredPermission) {
				http.Error(w, "missing permission", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// ProtectRoute protects a route with authentication and optional RBAC
func ProtectRoute(requiredRole, requiredPermission string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Auth check
			session := auth.GetSessionFromContext(r)
			if session == nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			roleCode, ok := session.Values["role"].(string)
			if !ok {
				http.Error(w, "role not found", http.StatusUnauthorized)
				return
			}

			// Role hierarchy check
			if requiredRole != "" && !CanAccess(requiredRole, roleCode) {
				http.Error(w, "insufficient role", http.StatusForbidden)
				return
			}

			// Permission check
			role, err := GetRole(roleCode)
			if err != nil {
				http.Error(w, "role not found", http.StatusForbidden)
				return
			}

			if requiredPermission != "" && !role.HasPermission(requiredPermission) {
				http.Error(w, "insufficient permission", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// GetRole returns a role by code from the default registry
func GetRole(code string) (*Role, error) {
	return rbac.GetRole(code)
}

// GetDefaultRoleRegistry returns the default role registry
func GetDefaultRoleRegistry() *RoleRegistry {
	return rbac.DefaultRoleRegistry
}

// IsAuthenticated checks if the user is authenticated
func IsAuthenticated(r *http.Request) bool {
	session := auth.GetSessionFromContext(r)
	if session == nil {
		return false
	}
	_, ok := session.Values["username"]
	return ok
}

// RoleFromContext returns the role code from the request context
func RoleFromContext(r *http.Request) (string, bool) {
	session := auth.GetSessionFromContext(r)
	if session == nil {
		return "", false
	}
	role, ok := session.Values["role"].(string)
	return role, ok
}

// PermissionFromContext returns the effective permissions from the request context
func PermissionFromContext(r *http.Request) ([]string, error) {
	session := auth.GetSessionFromContext(r)
	if session == nil {
		return nil, fmt.Errorf("no session found")
	}

	roleCode, ok := session.Values["role"].(string)
	if !ok {
		return nil, fmt.Errorf("role not found in session")
	}

	role, err := GetRole(roleCode)
	if err != nil {
		return nil, fmt.Errorf("role not found: %w", err)
	}

	return role.GetEffectivePermissions(rbac.GetDefaultRoleRegistry())
}

// HasAnyRequiredPermission checks if the user has any of the required permissions
func HasAnyRequiredPermission(r *http.Request, perms ...string) bool {
	permsFromCtx, err := PermissionFromContext(r)
	if err != nil {
		return false
	}

	for _, required := range perms {
		for _, p := range permsFromCtx {
			if p == required || p == "*:*" {
				return true
			}
		}
	}
	return false
}

// HasAllRequiredPermissions checks if the user has all of the required permissions
func HasAllRequiredPermissions(r *http.Request, perms ...string) bool {
	permsFromCtx, err := PermissionFromContext(r)
	if err != nil {
		return false
	}

	for _, required := range perms {
		found := false
		for _, p := range permsFromCtx {
			if p == required || p == "*:*" {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// GetUserFromContext returns the username from the request context
func GetUserFromContext(r *http.Request) string {
	session := auth.GetSessionFromContext(r)
	if session == nil {
		return ""
	}
	username, ok := session.Values["username"].(string)
	if !ok {
		return ""
	}
	return username
}

// GetRoleCodeFromContext returns the role code from the request context
func GetRoleCodeFromContext(r *http.Request) string {
	role, ok := RoleFromContext(r)
	if !ok {
		return ""
	}
	return role
}

// Context keys for middleware
var (
	sessionContextKey = "session"
	roleContextKey    = "role"
	usernameContextKey = "username"
)

// ContextWithSession adds session to context
func ContextWithSession(r *http.Request, s *auth.Session) *http.Request {
	ctx := r.Context()
	ctx = context.WithValue(ctx, sessionContextKey, s)
	return r.WithContext(ctx)
}

// ContextWithRole adds role to context
func ContextWithRole(r *http.Request, roleCode string) *http.Request {
	ctx := r.Context()
	ctx = context.WithValue(ctx, roleContextKey, roleCode)
	return r.WithContext(ctx)
}

// ContextWithUsername adds username to context
func ContextWithUsername(r *http.Request, username string) *http.Request {
	ctx := r.Context()
	ctx = context.WithValue(ctx, usernameContextKey, username)
	return r.WithContext(ctx)
}

// SessionFromContext retrieves session from request context
func SessionFromContext(r *http.Request) *auth.Session {
	if s, ok := r.Context().Value(sessionContextKey).(*auth.Session); ok {
		return s
	}
	return nil
}

// RoleFromContextTyped returns typed role from context
func RoleFromContextTyped(r *http.Request) string {
	if code, ok := r.Context().Value(roleContextKey).(string); ok {
		return code
	}
	return ""
}

// UsernameFromContext returns username from context
func UsernameFromContext(r *http.Request) string {
	if name, ok := r.Context().Value(usernameContextKey).(string); ok {
		return name
	}
	return ""
}
