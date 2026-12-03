package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rpl/rpl-web/internal/model"
	"github.com/rpl/rpl-web/internal/service"
	"github.com/rpl/rpl-web/internal/rbac"
)

// DashboardHandler handles dashboard-related HTTP requests
type DashboardHandler struct {
	service service.UserService
}

// NewDashboardHandler creates a new DashboardHandler
func NewDashboardHandler(svc service.UserService) *DashboardHandler {
	return &DashboardHandler{service: svc}
}

// Profile returns the user's profile
func (h *DashboardHandler) Profile(c *gin.Context) {
	userID, _ := c.Get("userID")
	user, err := h.service.Get(userID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": user,
	})
}

// Dashboard returns role-based dashboard data
func (h *DashboardHandler) Dashboard(c *gin.Context) {
	// Get user role from context
	roleCode, _ := c.Get("roleCode")

	// Get effective permissions
	registry := rbac.GetDefaultRoleRegistry()
	permissions, err := h.service.GetUserPermissions(c.Request)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get permissions"})
		return
	}

	// Get role name
	roleName := rbac.GetRoleName(roleCode.(string))

	c.JSON(http.StatusOK, gin.H{
		"role":       roleName,
		"permissions": permissions,
		"role_code":  roleCode,
	})
}

// HasDashboardAccess checks if the user can access the dashboard
func (h *DashboardHandler) HasDashboardAccess(c *gin.Context) {
	roleCode, exists := c.Get("roleCode")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "No role found"})
		return
	}

	canAccess := rbac.CanAccess("superadmin", roleCode.(string))
	c.JSON(http.StatusOK, gin.H{
		"has_access": canAccess,
		"role":       roleCode,
	})
}

// GetProgramInfo gets program information for a user
func (h *DashboardHandler) GetProgramInfo(c *gin.Context) {
	programCode := c.Query("program")
	if programCode == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Program code is required"})
		return
	}

	// Get program-specific roles
	roles := rbac.GetProgramRoleCodes(programCode)
	c.JSON(http.StatusOK, gin.H{
		"program_code": programCode,
		"roles":        roles,
	})
}

// GetUserActivityHistory gets user activity history
func (h *DashboardHandler) GetUserActivityHistory(c *gin.Context) {
	userID := c.Param("user_id")
	limit := 10
	if l := c.Query("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 {
			limit = n
		}
	}

	activities, err := h.service.GetUserActivityHistory(s.userRepo.db, userID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get activity history"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"activities": activities,
		"count":      len(activities),
	})
}

// SearchUsers searches for users
func (h *DashboardHandler) SearchUsers(c *gin.Context) {
	filter := &model.UserFilter{}

	if username := c.Query("username"); username != "" {
		filter.Username = username
	}
	if role := c.Query("role"); role != "" {
		filter.RoleCode = role
	}

	users, err := h.service.List(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search users"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"users": users,
		"count": len(users),
	})
}

// GetRoleHierarchy gets the role hierarchy
func (h *DashboardHandler) GetRoleHierarchy(c *gin.Context) {
	registry := rbac.GetDefaultRoleRegistry()
	roles := registry.GetAllRoles()

	var response []map[string]interface{}
	for _, role := range roles {
		perms, _ := role.GetEffectivePermissions(registry)
		response = append(response, map[string]interface{}{
			"code":        role.Code,
			"name":        role.Name,
			"permissions": perms,
			"level":       rbac.RoleLevel(role.Code),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"hierarchy": response,
	})
}

// GetRolePath gets the role path to root
func (h *DashboardHandler) GetRolePath(c *gin.Context) {
	roleCode := c.Param("role_code")
	path := rbac.GetHierarchyPath(roleCode)
	c.JSON(http.StatusOK, gin.H{
		"role_code": roleCode,
		"path":      path,
	})
}

// GetRoleSiblings gets sibling roles
func (h *DashboardHandler) GetRoleSiblings(c *gin.Context) {
	roleCode := c.Param("role_code")
	siblings := rbac.GetSiblings(roleCode)
	c.JSON(http.StatusOK, gin.H{
		"role_code": roleCode,
		"siblings":  siblings,
	})
}

// GetRoleCousins gets cousin roles
func (h *DashboardHandler) GetRoleCousins(c *gin.Context) {
	roleCode := c.Param("role_code")
	cousins := rbac.GetCousins(roleCode)
	c.JSON(http.StatusOK, gin.H{
		"role_code": roleCode,
		"cousins":   cousins,
	})
}

// GetRoleParent gets the parent role
func (h *DashboardHandler) GetRoleParent(c *gin.Context) {
	roleCode := c.Param("role_code")
	parent := rbac.GetParentRole(roleCode)
	c.JSON(http.StatusOK, gin.H{
		"role_code": roleCode,
		"parent":    parent,
	})
}

// GetRoleLevel gets the role level
func (h *DashboardHandler) GetRoleLevel(c *gin.Context) {
	roleCode := c.Param("role_code")
	level := rbac.RoleLevel(roleCode)
	c.JSON(http.StatusOK, gin.H{
		"role_code": roleCode,
		"level":     level,
	})
}

// BulkAuthorize checks multiple authorizations
func (h *DashboardHandler) BulkAuthorize(c *gin.Context) {
	var input struct {
		RoleCode   string                `json:"role_code" binding:"required"`
		Requests   []*model.RoleRequest `json:"requests" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	results := h.service.BulkAuthorize(input.RoleCode, input.Requests)
	c.JSON(http.StatusOK, gin.H{
		"results": results,
	})
}

// GetEffectivePermissions gets effective permissions for a user
func (h *DashboardHandler) GetEffectivePermissions(c *gin.Context) {
	userID := c.Param("user_id")
	perms, err := h.service.GetUserPermissions(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get permissions"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"permissions": perms,
	})
}

// HasAnyRequiredPermission checks if user has any required permission
func (h *DashboardHandler) HasAnyRequiredPermission(c *gin.Context) {
	userID := c.Param("user_id")
	var input struct {
		Permissions []string `json:"permissions" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	has := rbac.HasAnyRequiredPermission(c.Request, input.Permissions...)
	c.JSON(http.StatusOK, gin.H{
		"has_any_permission": has,
	})
}

// HasAllRequiredPermissions checks if user has all required permissions
func (h *DashboardHandler) HasAllRequiredPermissions(c *gin.Context) {
	userID := c.Param("user_id")
	var input struct {
		Permissions []string `json:"permissions" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	has := rbac.HasAllRequiredPermissions(c.Request, input.Permissions...)
	c.JSON(http.StatusOK, gin.H{
		"has_all_permissions": has,
	})
}
