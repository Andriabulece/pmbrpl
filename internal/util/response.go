package util

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// SuccessResponse returns a standard success response
func SuccessResponse(c *gin.Context, status int, data interface{}) {
	c.JSON(status, gin.H{
		"success": true,
	"data":    data,
	})
}

// ErrorResponse returns a standard error response
func ErrorResponse(c *gin.Context, status int, err error) {
	c.JSON(status, gin.H{
		"success": false,
		"error":   err.Error(),
	})
}

// NotFoundResponse returns a 404 response
func NotFoundResponse(c *gin.Context, message string) {
	c.JSON(http.StatusNotFound, gin.H{
		"success": false,
		"error":   message,
	})
}

// BadRequestResponse returns a 400 response
func BadRequestResponse(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, gin.H{
		"success": false,
		"error":   message,
	})
}

// ForbiddenResponse returns a 403 response
func ForbiddenResponse(c *gin.Context, message string) {
	c.JSON(http.StatusForbidden, gin.H{
		"success": false,
		"error":   message,
	})
}

// UnauthorizedResponse returns a 401 response
func UnauthorizedResponse(c *gin.Context, message string) {
	c.JSON(http.StatusUnauthorized, gin.H{
		"success": false,
		"error":   message,
	})
}

// CreatedResponse returns a 201 response
func CreatedResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    data,
	})
}

// OKResponse returns a 200 response
func OKResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    data,
	})
}

// PaginatedResponse returns a paginated response
func PaginatedResponse(c *gin.Context, data interface{}, meta model.PaginationMeta) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    data,
		"meta":    meta,
	})
}

// APIError represents an API error
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

// Error implements the error interface
func (e *APIError) Error() string {
	return e.Message
}

// NewAPIError creates a new API error
func NewAPIError(code, message, field string) *APIError {
	return &APIError{
		Code:    code,
		Message: message,
		Field:   field,
	}
}

// APIValidationError represents a validation error
type APIValidationError struct {
	Errors []*APIError `json:"errors"`
}

// Error implements the error interface
func (e *APIValidationError) Error() string {
	return "validation error"
}

// NewAPIValidationError creates a new validation error
func NewAPIValidationError(errors []*APIError) *APIValidationError {
	return &APIValidationError{
		Errors: errors,
	}
}

// AddAPIError adds an error to the validation error
func (e *APIValidationError) AddAPIError(code, message, field string) {
	e.Errors = append(e.Errors, NewAPIError(code, message, field))
}

// HasErrors checks if there are any errors
func (e *APIValidationError) HasErrors() bool {
	return len(e.Errors) > 0
}

// ValidationErrors returns the validation errors
func (e *APIValidationError) ValidationErrors() []*APIError {
	return e.Errors
}

// WriteError writes an error response
func WriteError(c *gin.Context, status int, err error) {
	if apiErr, ok := err.(*APIError); ok {
		c.JSON(status, gin.H{
			"success": false,
			"error":   apiErr.Message,
			"code":    apiErr.Code,
		})
		return
	}

	c.JSON(status, gin.H{
		"success": false,
		"error":   err.Error(),
	})
}

// WriteValidationErrors writes validation error responses
func WriteValidationErrors(c *gin.Context, err error) {
	if validationErr, ok := err.(*APIValidationError); ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"errors":  validationErr.ValidationErrors(),
		})
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{
		"success": false,
		"error":   err.Error(),
	})
}

// MetaResponse returns pagination metadata
func MetaResponse(c *gin.Context, total, page, pageSize int) {
	totalPages := (total + pageSize - 1) / pageSize // ceiling

	meta := model.PaginationMeta{
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"meta":    meta,
	})
}

// EmptyResponse returns an empty success response
func EmptyResponse(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    nil,
	})
}

// Meta adds pagination metadata to a Gin context
func MetaToContext(c *gin.Context, total, page, pageSize int) {
	totalPages := (total + pageSize - 1) / pageSize
	hasNext := page < totalPages
	hasPrev := page > 1

	c.Header("X-Total-Count", strconv.Itoa(total))
	c.Header("X-Page", strconv.Itoa(page))
	c.Header("X-Page-Size", strconv.Itoa(pageSize))
	c.Header("X-Total-Pages", strconv.Itoa(totalPages))
	c.Header("X-Has-Next", strconv.FormatBool(hasNext))
	c.Header("X-Has-Prev", strconv.FormatBool(hasPrev))
}
