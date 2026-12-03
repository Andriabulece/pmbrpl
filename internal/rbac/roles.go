package rbac

import (
	"errors"
	"fmt"
	"strings"
)

// Role represents a role in the RBAC system
type Role struct {
	ID        string
	Code      string
	Name      string
	Parent    *Role // Parent role for hierarchy
	Children  []*Role
	Permissions []string // Direct permissions
}

// RoleRegistry holds all registered roles
type RoleRegistry struct {
	roles map[string]*Role
}

// NewRoleRegistry creates a new role registry
func NewRoleRegistry() *RoleRegistry {
	return &RoleRegistry{
		roles: make(map[string]*Role),
	}
}

// RegisterRole registers a role in the registry
func (rr *RoleRegistry) RegisterRole(role *Role) error {
	if role.Code == "" {
		return errors.New("role code cannot be empty")
	}
	if _, exists := rr.roles[role.Code]; exists {
		return fmt.Errorf("role already registered: %s", role.Code)
	}
	rr.roles[role.Code] = role
	// Also register by ID if set
	if role.ID != "" {
		rr.roles[role.ID] = role
	}
	return nil
}

// GetRole returns a role by code
func (rr *RoleRegistry) GetRole(code string) (*Role, error) {
	role, ok := rr.roles[code]
	if !ok {
		return nil, fmt.Errorf("role not found: %s", code)
	}
	return role, nil
}

// GetAllRoles returns all registered roles
func (rr *RoleRegistry) GetAllRoles() []*Role {
	var roles []*Role
	for _, role := range rr.roles {
		roles = append(roles, role)
	}
	return roles
}

// GetRoleCode returns the code of a role
func (r *Role) GetRoleCode() string {
	return r.Code
}

// HasParent checks if the role has a parent
func (r *Role) HasParent() bool {
	return r.Parent != nil
}

// HasChild checks if the role has children
func (r *Role) HasChildren() bool {
	return len(r.Children) > 0
}

// AddChild adds a child role
func (r *Role) AddChild(child *Role) error {
	if child == nil {
		return errors.New("child role cannot be nil")
	}
	// Prevent circular references
	if r.isAncestorOf(child) {
		return errors.New("cannot add child: would create circular reference")
	}
	r.Children = append(r.Children, child)
	child.Parent = r
	return nil
}

// isAncestorOf checks if this role is an ancestor of the given role
func (r *Role) isAncestorOf(target *Role, visited ...*Role) bool {
	// Check if already visited (cycle detection)
	for _, v := range visited {
		if v.Code == r.Code {
			return false // Cycle detected
		}
	}

	visited = append(visited, r)

	// Base case: if this is the target
	if r.Code == target.Code {
		return true
	}

	// Recursive case: check children
	for _, child := range r.Children {
		if child.isAncestorOf(target, visited...) {
			return true
		}
	}

	return false
}

// HasPermission checks if a role has a specific permission
func (r *Role) HasPermission(perm string) bool {
	for _, p := range r.Permissions {
		if p == perm {
			return true
		}
	}
	return false
}

// HasAnyPermission checks if a role has any of the given permissions
func (r *Role) HasAnyPermission(perms []string) bool {
	for _, p := range perms {
		if r.HasPermission(p) {
			return true
		}
	}
	return false
}

// HasAllPermissions checks if a role has all of the given permissions
func (r *Role) HasAllPermissions(perms []string) bool {
	for _, p := range perms {
		if !r.HasPermission(p) {
			return false
		}
	}
	return true
}

// GetEffectivePermissions returns all permissions including inherited ones
func (r *Role) GetEffectivePermissions(registry *RoleRegistry) ([]string, error) {
	perms := make(map[string]bool)

	// Collect permissions from this role and all ancestors
	current := r
	for current != nil {
		for _, p := range current.Permissions {
			perms[p] = true
		}
		current = current.Parent
	}

	result := make([]string, 0, len(perms))
	for p := range perms {
		result = append(result, p)
	}
	return result, nil
}

// GetInheritedPermissions returns permissions inherited from parent roles
func (r *Role) GetInheritedPermissions(registry *RoleRegistry) ([]string, error) {
	var perms []string
	current := r.Parent
	for current != nil {
		for _, p := range current.Permissions {
			// Check if already added
			found := false
			for _, existing := range perms {
				if existing == p {
					found = true
					break
				}
			}
			if !found {
				perms = append(perms, p)
			}
		}
		current = current.Parent
	}
	return perms, nil
}

// RoleHierarchy defines the default role hierarchy for the application
var RoleHierarchy = func(rr *RoleRegistry) error {
	// Super Admin - highest level, full access
	superadmin := &Role{
		Code: "superadmin",
		Name: "Super Admin",
		Permissions: []string{
			"*:*", // Wildcard: all permissions on all resources
		},
	}

	// Admin - system administration
	admin := &Role{
		Code: "admin",
		Name: "Admin",
		Permissions: []string{
			"users:manage",
			"roles:manage",
			"permissions:manage",
			"profiles:manage",
			"system:config",
		},
	}

	// Dekan - faculty dean
	dekan := &Role{
		Code: "dekan",
		Name: "Dekan",
		Permissions: []string{
			"profiles:view",
			"courses:manage",
			"students:view",
			"grades:view",
		},
	}

	// Wakil Dekan - vice dean
	wakildekan := &Role{
		Code: "wakildekan",
		Name: "Wakil Dekan",
		Permissions: []string{
			"profiles:view",
			"courses:view",
			"students:view",
		},
	}

	// Kabag TU - head of academic affairs
	kabag_tu := &Role{
		Code: "kabag_tu",
		Name: "Kabag TU",
		Permissions: []string{
			"academics:manage",
			"students:manage",
			"transcripts:manage",
		},
	}

	// Keuangan - finance
	keuangan := &Role{
		Code: "keuangan",
		Name: "Keuangan",
		Permissions: []string{
			"finances:view",
			"budgets:manage",
			"payments:view",
		},
	}

	// Ketua Prodi - program heads (generic)
	ketuaProdi := &Role{
		Code: "ketuaprodi",
		Name: "Ketua Program Studi",
		Permissions: []string{
			"courses:manage",
			"students:manage",
			"grades:view",
			"programs:manage",
		},
	}

	// Staf Prodi - program staff
	staftProdi := &Role{
		Code: "staftprodi",
		Name: "Staf Program Studi",
		Permissions: []string{
			"courses:view",
			"students:view",
			"grades:view",
		},
	}

	// Dosen - lecturer
	dosen := &Role{
		Code: "dosen",
		Name: "Dosen",
		Permissions: []string{
			"courses:view",
			"grades:input",
			"students:view",
		},
	}

	// Mahasiswa - student
	mahasiswa := &Role{
		Code: "mahasiswa",
		Name: "Mahasiswa",
		Permissions: []string{
			"courses:view",
			"grades:view",
			"personal:view",
		},
	}

	// Register all roles
	roles := []*Role{
		superadmin, admin, dekan, wakildekan, kabag_tu, keuangan,
		ketuaProdi, staftProdi, dosen, mahasiswa,
	}

	for _, role := range roles {
		if err := rr.RegisterRole(role); err != nil {
			return fmt.Errorf("registering role %s: %w", role.Code, err)
		}
	}

	// Set up hierarchy (parent-child relationships)
	// superadmin > admin > dekan > ...
	// admin > dekano > ...
	// admin > wakildekan > ...
	// admin > kabag_tu > ...
	// admin > keuangan > ...
	// admin > ketuaProdi > ...
	// admin > staftProdi > ...
	// admin > dosen > ...
	// admin > mahasiswa

	// Admin is parent of dekano, wakildekan, kabag_tu, keuangan
	if err := admin.AddChild(dekan); err != nil {
		return fmt.Errorf("setting hierarchy: %w", err)
	}
	if err := admin.AddChild(wakildekan); err != nil {
		return fmt.Errorf("setting hierarchy: %w", err)
	}
	if err := admin.AddChild(kabag_tu); err != nil {
		return fmt.Errorf("setting hierarchy: %w", err)
	}
	if err := admin.AddChild(keuangan); err != nil {
		return fmt.Errorf("setting hierarchy: %w", err)
	}

	// Ketua Prodi and Staf Prodi are children of admin
	if err := admin.AddChild(ketuaProdi); err != nil {
		return fmt.Errorf("setting hierarchy: %w", err)
	}
	if err := admin.AddChild(staftProdi); err != nil {
		return fmt.Errorf("setting hierarchy: %w", err)
	}

	// Dosen is child of admin
	if err := admin.AddChild(dosen); err != nil {
		return fmt.Errorf("setting hierarchy: %w", err)
	}

	// Mahasiswa is child of admin
	if err := admin.AddChild(mahasiswa); err != nil {
		return fmt.Errorf("setting hierarchy: %w", err)
	}

	// Program-specific roles (children of respective program heads)
	programCodes := []string{"IP", "HI", "MIP", "MHI", "S3IP"}

	// Create program-specific Ketua Prodi roles
	for _, code := range programCodes {
		prodiKetua := &Role{
			Code: fmt.Sprintf("ketuaprodi_%s", code),
			Name: fmt.Sprintf("Ketua Prodi %s", code),
			Permissions: []string{
				"courses:manage",
				"students:manage",
				"grades:view",
				fmt.Sprintf("program:%s:manage", code),
			},
		}
		if err := ketuaProdi.AddChild(prodiKetua); err != nil {
			return fmt.Errorf("registering program role %s: %w", prodiKetua.Code, err)
		}

		// Create program-specific Staf Prodi roles
		prodiStaf := &Role{
			Code: fmt.Sprintf("staftprodi_%s", code),
			Name: fmt.Sprintf("Staf Prodi %s", code),
			Permissions: []string{
				"courses:view",
				"students:view",
				"grades:view",
				fmt.Sprintf("program:%s:view", code),
			},
		}
		if err := staftProdi.AddChild(prodiStaf); err != nil {
			return fmt.Errorf("registering program role %s: %w", prodiStaf.Code, err)
		}

		// Create program-specific Dosen roles
		prodiDosen := &Role{
			Code: fmt.Sprintf("dosen_%s", code),
			Name: fmt.Sprintf("Dosen %s", code),
			Permissions: []string{
				"courses:view",
				"grades:input",
				"students:view",
				fmt.Sprintf("program:%s:view", code),
			},
		}
		if err := dosen.AddChild(prodiDosen); err != nil {
			return fmt.Errorf("registering program role %s: %w", prodiDosen.Code, err)
		}

		// Create program-specific Mahasiswa roles (each student belongs to a program)
		prodiMahasiswa := &Role{
			Code: fmt.Sprintf("mahasiswa_%s", code),
			Name: fmt.Sprintf("Mahasiswa %s", code),
			Permissions: []string{
				"courses:view",
				"grades:view",
				fmt.Sprintf("program:%s:view", code),
				"personal:view",
			},
		}
		if err := prodiDosen.AddChild(prodiMahasiswa); err != nil {
			return fmt.Errorf("registering program role %s: %w", prodiMahasiswa.Code, err)
		}
	}

	return nil
}(&RoleRegistry{}). // Initialize with default hierarchy
	nil

// Common application permissions
var (
	// User management permissions
	PermissionUserManage = "users:manage"
	PermissionUserView   = "users:view"

	// Role management permissions
	PermissionRoleManage = "roles:manage"
	PermissionRoleView   = "roles:view"

	// Profile permissions
	PermissionProfileManage = "profiles:manage"
	PermissionProfileView   = "profiles:view"

	// Course permissions
	PermissionCourseManage = "courses:manage"
	PermissionCourseView   = "courses:view"

	// Student permissions
	PermissionStudentManage = "students:manage"
	PermissionStudentView   = "students:view"

	// Grade permissions
	PermissionGradeView    = "grades:view"
	PermissionGradeInput   = "grades:input"
	PermissionGradeManage  = "grades:manage"

	// Academic permissions
	PermissionAcademicsManage = "academics:manage"

	// Financial permissions
	PermissionFinancesView = "finances:view"
	PermissionBudgetsManage = "budgets:manage"
	PermissionPaymentsView = "payments:view"

	// Program permissions
	PermissionProgramManage = "programs:manage"
	PermissionProgramView   = "programs:view"

	// Wildcard permission (all permissions)
	PermissionAll = ":*"
)

// DefaultRoleRegistry is the default role registry with pre-configured hierarchy
var DefaultRoleRegistry *RoleRegistry

func init() {
	rr := NewRoleRegistry()
	if err := RoleHierarchy(rr); err != nil {
		panic(fmt.Errorf("fatal error initializing role hierarchy: %w", err))
	}
	DefaultRoleRegistry = rr
}

// Common errors
var (
	ErrRoleNotFound       = errors.New("role not found")
	ErrPermissionDenied   = errors.New("permission denied")
	ErrInvalidRoleCode    = errors.New("invalid role code")
	ErrCircularReference  = errors.New("circular role reference detected")
)

// RoleNotFound returns an error for missing roles
func RoleNotFound(code string) error {
	return fmt.Errorf("%w: %s", ErrRoleNotFound, code)
}

// PermissionDenied returns a permission denied error
func PermissionDenied(roleCode, permission string) error {
	return fmt.Errorf("%w: role %s has no permission %s", ErrPermissionDenied, roleCode, permission)
}

// IsSuperAdmin checks if a role code is superadmin
func IsSuperAdmin(code string) bool {
	return code == "superadmin"
}

// IsAdminOrAbove checks if a role is admin or superadmin
func IsAdminOrAbove(code string) bool {
	return code == "admin" || code == "superadmin"
}

// RoleLevel returns the hierarchical level of a role
// superadmin: 0, admin: 1, dekan: 2, wakildekan: 2, kabag_tu: 2, keuangan: 2,
// ketuaprodi: 2, staftprodi: 2, dosen: 2, mahasiswa: 3
func RoleLevel(code string) int {
	switch code {
	case "superadmin":
		return 0
	case "admin":
		return 1
	case "dekan", "wakildekan", "kabag_tu", "keuangan":
		return 2
	case "ketuaprodi", "staftprodi", "dosen":
		return 3
	case "mahasiswa":
		return 4
	default:
		return 99 // Unknown
	}
}

// CanAccess checks if a role can access a higher-level role
func CanAccess(higher, lower string) bool {
	higherLevel := RoleLevel(higher)
	lowerLevel := RoleLevel(lower)
	return higherLevel <= lowerLevel
}

// String returns the string representation of a role
func (r *Role) String() string {
	return fmt.Sprintf("%s (%s)", r.Name, r.Code)
}

// PermissionsString returns the string representation of permissions
func (r *Role) PermissionsString() string {
	return strings.Join(r.Permissions, ", ")
}

// EffectivePermissionsString returns effective permissions (including inherited)
func (r *Role) EffectivePermissionsString(registry *RoleRegistry) (string, error) {
	perms, err := r.GetEffectivePermissions(registry)
	if err != nil {
		return "", err
	}
	return strings.Join(perms, ", "), nil
}

// Clone clones a role
func (r *Role) Clone() *Role {
	children := make([]*Role, len(r.Children))
	for i, child := range r.Children {
		children[i] = child.Clone()
	}
	return &Role{
		ID:        r.ID,
		Code:      r.Code,
		Name:      r.Name,
		Permissions: append([]string{}, r.Permissions...),
		Children:  children,
		Parent:    r.Parent,
	}
}

// DeepClone clones a role with all descendants
func (r *Role) DeepClone() *Role {
	cloned := r.Clone()
	for i, child := range cloned.Children {
		cloned.Children[i] = child.DeepClone()
		cloned.Children[i].Parent = cloned
	}
	return cloned
}

// ValidateCode validates a role code format
func ValidateCode(code string) bool {
	if code == "" {
		return false
	}
	// Role codes should be lowercase, can contain underscores
	return strings.ToLower(code) == code && !strings.Contains(code, " ")
}

// IsValidRoleCode checks if a role code is valid
func IsValidRoleCode(code string) bool {
	return ValidateCode(code)
}

// GetRolePath returns the path from a role to the root
func (r *Role) GetRolePath() []*Role {
	var path []*Role
	current := r
	for current != nil {
		path = append(path, current)
		current = current.Parent
	}
	return path
}

// GetAncestors returns all ancestor roles
func (r *Role) GetAncestors() []*Role {
	return r.GetRolePath()[1:] // Exclude self
}

// GetDescendants returns all descendant roles
func (r *Role) GetDescendants(registry *RoleRegistry) []*Role {
	var descendants []*Role
	var visit func(*Role)
	visit = func(role *Role) {
		for _, child := range role.Children {
			descendants = append(descendants, child)
			visit(child)
		}
	}
	visit(r)
	return descendants
}

// GetSiblingRoles returns sibling roles (same parent)
func (r *Role) GetSiblingRoles(registry *RoleRegistry) []*Role {
	if r.Parent == nil {
		return nil
	}
	var siblings []*Role
	for _, child := range r.Parent.Children {
		if child.Code != r.Code {
			siblings = append(siblings, child)
		}
	}
	return siblings
}

// GetCousinRoles returns cousin roles (nephews/nieces)
func (r *Role) GetCousinRoles(registry *RoleRegistry) []*Role {
	siblings := r.GetSiblingRoles(registry)
	var cousins []*Role
	for _, sibling := range siblings {
		cousins = append(cousins, sibling.GetDescendants(registry)...)
	}
	return cousins
}

// IsRoleInHierarchy checks if a role is in the hierarchy of another role
func (r *Role) IsRoleInHierarchy(target *Role, registry *RoleRegistry) bool {
	// Check if target is an ancestor
	current := r.Parent
	for current != nil {
		if current.Code == target.Code {
			return true
		}
		current = current.Parent
	}
	// Check if target is a descendant
	descendants := r.GetDescendants(registry)
	for _, d := range descendants {
		if d.Code == target.Code {
			return true
		}
	}
	return false
}

// RoleInterface defines the minimum interface for a role
type RoleInterface interface {
	GetCode() string
	GetName() string
	HasPermission(perm string) bool
	GetEffectivePermissions(registry *RoleRegistry) ([]string, error)
}

// RoleConcrete implements RoleInterface
type RoleConcrete struct {
	*Role
}

// NewRoleConcrete creates a new RoleConcrete
func NewRoleConcrete(code, name string) *RoleConcrete {
	return &RoleConcrete{
		Role: &Role{
			Code: code,
			Name: name,
		},
	}
}

// Ensure RoleConcrete implements RoleInterface
var _ RoleInterface = (*RoleConcrete)(nil)

// GetCode implements RoleInterface
func (rc *RoleConcrete) GetCode() string {
	return rc.Role.Code
}

// GetName implements RoleInterface
func (rc *RoleConcrete) GetName() string {
	return rc.Role.Name
}

// HasPermission implements RoleInterface
func (rc *RoleConcrete) HasPermission(perm string) bool {
	return rc.Role.HasPermission(perm)
}

// GetEffectivePermissions implements RoleInterface
func (rc *RoleConcrete) GetEffectivePermissions(registry *RoleRegistry) ([]string, error) {
	return rc.Role.GetEffectivePermissions(registry)
}

// RBACMiddlewareOptions options for RBAC middleware
type RBACMiddlewareOptions struct {
	RequiredPermission string
	RequiredRole       string
	// AllowPublic allows access without authentication
	AllowPublic bool
	// ErrorHandler custom error handler
	ErrorHandler func(w http.ResponseWriter, r *http.Request, err error)
}

// RBACMiddleware creates middleware for role-based access control
func RBACMiddleware(opts *RBACMiddlewareOptions) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Check if public access is allowed
			if opts.AllowPublic {
				next.ServeHTTP(w, r)
				return
			}

			// Get session from context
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

			// Get the role from registry
			role, err := rbac.GetRole(roleCode)
			if err != nil {
				http.Error(w, "role not found", http.StatusForbidden)
				return
			}

			// Check required role if specified
			if opts.RequiredRole != "" {
				if !rbac.CanAccess(opts.RequiredRole, roleCode) {
					http.Error(w, "insufficient role level", http.StatusForbidden)
					return
				}
			}

			// Check required permission if specified
			if opts.RequiredPermission != "" {
				if !role.HasPermission(opts.RequiredPermission) {
					http.Error(w, "missing permission", http.StatusForbidden)
					return
				}
			}

			// Continue to next handler
			next.ServeHTTP(w, r)
		})
	}
}

// Authorizer authorizes requests based on RBAC
type Authorizer struct {
	registry *RoleRegistry
}

// NewAuthorizer creates a new authorizer
func NewAuthorizer(registry *RoleRegistry) *Authorizer {
	return &Authorizer{registry: registry}
}

// Authorize checks if a user with the given role can perform an action
func (a *Authorizer) Authorize(roleCode, action, resource string) error {
	role, err := a.registry.GetRole(roleCode)
	if err != nil {
		return fmt.Errorf("getting role: %w", err)
	}

	// Check direct permission
	permFormat := fmt.Sprintf("%s:%s", action, resource)
	if role.HasPermission(permFormat) {
		return nil
	}

	// Check effective permissions (including inherited)
	effectivePerms, err := role.GetEffectivePermissions(a.registry)
	if err != nil {
		return fmt.Errorf("getting effective permissions: %w", err)
	}

	for _, perm := range effectivePerms {
		if perm == "*:*" || strings.HasPrefix(perm, action+":") {
			return nil
		}
	}

	return fmt.Errorf("permission denied: role %s cannot %s %s", roleCode, action, resource)
}

// AuthorizeWithRole checks authorization with a Role object
func (a *Authorizer) AuthorizeWithRole(role *Role, action, resource string) error {
	permFormat := fmt.Sprintf("%s:%s", action, resource)
	if role.HasPermission(permFormat) {
		return nil
	}

	effectivePerms, err := role.GetEffectivePermissions(a.registry)
	if err != nil {
		return fmt.Errorf("getting effective permissions: %w", err)
	}

	for _, perm := range effectivePerms {
		if perm == "*:*" || strings.HasPrefix(perm, action+":") {
			return nil
		}
	}

	return fmt.Errorf("permission denied: cannot %s %s", action, resource)
}

// ActionResource parses an action:resource string
func ParseActionResource(s string) (action, resource string, ok bool) {
	parts := strings.SplitN(s, ":", 2)
	if len(parts) == 2 {
		return parts[0], parts[1], true
	}
	return "", "", false
}

// RoleRequest represents a role-based access request
type RoleRequest struct {
	RoleCode   string
	Action     string
	Resource   string
	Permission string
}

// CheckRoleRequest checks if a role can perform a request
func (a *Authorizer) CheckRoleRequest(roleCode string, req *RoleRequest) error {
	role, err := a.registry.GetRole(roleCode)
	if err != nil {
		return fmt.Errorf("getting role: %w", err)
	}

	// Determine what to check
	permToCheck := req.Permission
	if permToCheck == "" {
		permToCheck = fmt.Sprintf("%s:%s", req.Action, req.Resource)
	}

	// Check direct permission
	if role.HasPermission(permToCheck) {
		return nil
	}

	// Check effective permissions
	effectivePerms, err := role.GetEffectivePermissions(a.registry)
	if err != nil {
		return fmt.Errorf("getting effective permissions: %w", err)
	}

	for _, perm := range effectivePerms {
		if perm == "*:*" || perm == permToCheck {
			return nil
		}
		if strings.HasPrefix(perm, req.Action+":") {
			return nil
		}
	}

	return fmt.Errorf("permission denied: role %s cannot %s %s", roleCode, req.Action, req.Resource)
}

// BulkAuthorize checks multiple authorizations at once
func (a *Authorizer) BulkAuthorize(roleCode string, requests []*RoleRequest) (map[string]error) {
	results := make(map[string]error)
	role, err := a.registry.GetRole(roleCode)
	if err != nil {
		for range requests {
			results["*"] = fmt.Errorf("role not found: %w", err)
		}
		return results
	}

	for _, req := range requests {
		results[req.Action+":"+req.Resource] = a.AuthorizeWithRole(role, req.Action, req.Resource)
	}
	return results
}

// Summary returns a role summary
func (r *Role) Summary(registry *RoleRegistry) string {
	effectivePerms, err := r.GetEffectivePermissions(registry)
	if err != nil {
		return r.String() + ": error getting effective permissions"
	}

	return fmt.Sprintf("%s\n  Permissions: %s\n  Inherited from: %s",
		r.String(),
		strings.Join(effectivePerms, ", "),
		r.GetRolePath()[1:].String()) // Skip self, show ancestors
}

// ValidateHierarchy validates the role hierarchy
func ValidateHierarchy(registry *RoleRegistry) error {
	// Check for circular references
	roles := registry.GetAllRoles()
	for _, role := range roles {
		// Check if role is its own ancestor
		if role.isAncestorOf(role) {
			return fmt.Errorf("circular reference detected for role: %s", role.Code)
		}
	}

	// Verify all non-superadmin roles have a path to superadmin
	// (directly or indirectly through admin)
	for _, role := range roles {
		if role.Code == "superadmin" {
			continue
		}
		// Should be able to reach admin or superadmin through parent chain
		current := role
		reachedAdmin := false
		for current != nil {
			if current.Code == "admin" || current.Code == "superadmin" {
				reachedAdmin = true
				break
			}
			current = current.Parent
		}
		if !reachedAdmin {
			return fmt.Errorf("role %s is not connected to hierarchy", role.Code)
		}
	}

	return nil
}

// InitDefaultRoles initializes default roles if not already present
func InitDefaultRoles() *RoleRegistry {
	rr := NewRoleRegistry()
	if err := RoleHierarchy(rr); err != nil {
		panic(fmt.Errorf("fatal error initializing role hierarchy: %w", err))
	}
	return rr
}

// RoleValidation validates role configurations
type RoleValidation struct {
	Registry *RoleRegistry
}

// Validate checks role validation rules
func (rv *RoleValidation) Validate() error {
	return rv.Registry.ValidateHierarchy()
}

// GetRoleByCode gets a role by code with validation
func (rv *RoleValidation) GetRoleByCode(code string) (*Role, error) {
	if !rbac.ValidateCode(code) {
		return nil, fmt.Errorf("invalid role code: %s", code)
	}
	return rv.Registry.GetRole(code)
}

// BulkRoleValidation validates multiple role codes
func (rv *RoleValidation) BulkRoleValidation(codes []string) (map[string]error) {
	results := make(map[string]error)
	for _, code := range codes {
		if !rbac.ValidateCode(code) {
			results[code] = fmt.Errorf("invalid role code format: %s", code)
		} else {
			_, err := rv.Registry.GetRole(code)
			if err != nil {
				results[code] = err
			}
		}
	}
	return results
}
