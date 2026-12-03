package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rpl/rpl-web/internal/model"
	"github.com/rpl/rpl-web/internal/service"
	"github.com/rpl/rpl-web/internal/repository"
	"github.com/rpl/rpl-web/internal/rbac"
)

// UserHandler handles user-related HTTP requests
type UserHandler struct {
	service  service.UserService
	repo     repository.UserRepository
	roleRepo repository.RoleRepository
}

// NewUserHandler creates a new UserHandler
func NewUserHandler(svc service.UserService, repo repository.UserRepository, roleRepo repository.RoleRepository) *UserHandler {
	return &UserHandler{service: svc, repo: repo, roleRepo: roleRepo}
}

// CreateUser creates a new user
func (h *UserHandler) CreateUser(c *gin.Context) {
	var input model.UserCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.Create(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "User created successfully",
		"user":    resp,
	})
}

// GetUser gets a user by ID
func (h *UserHandler) GetUser(c *gin.Context) {
	id := c.Param("id")
	resp, err := h.service.Get(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": resp,
	})
}

// GetUserByUsername gets a user by username
func (h *UserHandler) GetUserByUsername(c *gin.Context) {
	username := c.Param("username")
	resp, err := h.service.GetByUsername(username)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": resp,
	})
}

// UpdateUser updates a user
func (h *UserHandler) UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var input model.UserUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.Update(id, &input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User updated successfully",
		"user":    resp,
	})
}

// DeleteUser deletes a user
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id := c.Param("id")
	err := h.service.Delete(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User deleted successfully",
	})
}

// SoftDeleteUser soft-deletes a user
func (h *UserHandler) SoftDeleteUser(c *gin.Context) {
	id := c.Param("id")
	err := h.service.SoftDelete(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User soft-deleted successfully",
	})
}

// ListUsers lists users with filtering
func (h *UserHandler) ListUsers(c *gin.Context) {
	filter := &model.UserFilter{}

	// Apply query parameter filters
	if username := c.Query("username"); username != "" {
		filter.Username = username
	}
	if role := c.Query("role"); role != "" {
		filter.RoleCode = role
	}
	if active := c.Query("active"); active != "" {
		isActive := true
		if active == "false" {
			isActive = false
		}
		filter.IsActive = &isActive
	}

	users, err := h.service.List(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list users"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"users": users,
		"count": len(users),
	})
}

// ChangePassword changes a user's password
func (h *UserHandler) ChangePassword(c *gin.Context) {
	id := c.Param("id")
	var input struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=8"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.service.ChangePassword(id, input.OldPassword, input.NewPassword)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Password changed successfully",
	})
}

// GetEffectiveRole gets the effective role for a user
func (h *UserHandler) GetEffectiveRole(c *gin.Context) {
	id := c.Param("id")
	role, err := h.service.GetEffectiveRole(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get effective role"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"role": role,
	})
}

// HasPermission checks if a user has a specific permission
func (h *UserHandler) HasPermission(c *gin.Context) {
	id := c.Param("id")
	var input struct {
		Permission string `json:"permission" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	has, err := h.service.HasPermission(id, input.Permission)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check permission"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"has_permission": has,
	})
}

// HasAnyPermission checks if a user has any of the given permissions
func (h *UserHandler) HasAnyPermission(c *gin.Context) {
	id := c.Param("id")
	var input struct {
		Permissions []string `json:"permissions" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	has, err := h.service.HasAnyPermission(id, input.Permissions...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check permissions"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"has_any_permission": has,
	})
}

// HasAllPermissions checks if a user has all of the given permissions
func (h *UserHandler) HasAllPermissions(c *gin.Context) {
	id := c.Param("id")
	var input struct {
		Permissions []string `json:"permissions" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	has, err := h.service.HasAllPermissions(id, input.Permissions...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check permissions"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"has_all_permissions": has,
	})
}

// SeedDefaultData seeds default data
func (h *UserHandler) SeedDefaultData(c *gin.Context) {
	err := h.service.SeedDefaultData()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to seed data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Default data seeded successfully",
	})
}
