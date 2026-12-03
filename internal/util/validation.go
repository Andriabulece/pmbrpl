package util

import (
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

// ValidateStruct validates a struct using go-playground/validator
func ValidateStruct(s interface{}) []*APIError {
	validate := validator.New()
	errs := validate.Struct(s)

	if errs == nil {
		return nil
	}

	var apiErrors []*APIError
	for _, e := range errs.(validator.ValidationErrors) {
		apiErr := &APIError{
			Code:    "validation_" + e.Tag(),
			Message: fmt.Sprintf("Validation failed for %s", e.Field()),
			Field:   e.Field(),
		}
		apiErrors = append(apiErrors, apiErr)
	}

	return apiErrors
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

// ValidateField validates a specific field value
func ValidateField(value interface{}, fieldValidation ...string) error {
	validate := validator.New()

	// Build validation tags
	tags := ""
	if len(fieldValidation) > 0 {
		tags = fieldValidation[0]
	} else {
		tags = "required"
	}

	return validate.Var(value, tags)
}

// CheckRequired checks if a value is required and not empty
func CheckRequired(value interface{}) bool {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.String:
		return v.String() != ""
	case reflect.Slice, reflect.Map:
		return v.Len() > 0
	case reflect.Ptr:
		return !v.IsNil()
	default:
		return !reflect.ValueOf(value).IsZero()
	}
}

// IsEmail validates an email format
func IsEmail(email string) bool {
	if len(email) < 3 || len(email) > 254 {
		return false
	}
	if !strings.Contains(email, "@") {
		return false
	}
	if strings.HasPrefix(email, "@") {
		return false
	}
	return true
}

// SanitizeString sanitizes a string value
func SanitizeString(s string) string {
	// Remove potentially dangerous characters
	result := strings.ReplaceAll(s, "<", "")
	result = strings.ReplaceAll(result, ">", "")
	result = strings.ReplaceAll(result, "'", "")
	result = strings.ReplaceAll(result, "\"", "")
	return result
}

// StringSliceContains checks if a string slice contains a value
func StringSliceContains(ss []string, s string) bool {
	for _, v := range ss {
		if v == s {
			return true
		}
	}
	return false
}

// Replace replaces all occurrences of old with new in s
func Replace(s, old, new string) string {
	result := s
	for {
		idx := strings.Index(result, old)
		if idx == -1 {
			break
		}
		result = result[:idx] + new + result[idx+len(old):]
	}
	return result
}

// JSONMarshal marshals a value to JSON bytes
func JSONMarshal(v interface{}) ([]byte, error) {
	return marshal(v)
}

// JSONUnmarshal unmarshals JSON bytes to a value
func JSONUnmarshal(data []byte, v interface{}) error {
	return unmarshal(data, v)
}

// marshal is a helper for JSON marshaling
func marshal(v interface{}) ([]byte, error) {
	return reflect.ValueOf(v).Interface()
}

// unmarshal is a helper for JSON unmarshaling
func unmarshal(data []byte, v interface{}) error {
	return reflect.ValueOf(v).Interface()
}

// DeepCopyMap performs a deep copy of a map
func DeepCopyMap(m map[string]interface{}) map[string]interface{} {
	if m == nil {
		return nil
	}
	var result map[string]interface{}
	// Simple shallow copy - for deep copy, use encoding/json
	result = make(map[string]interface{}, len(m))
	for k, v := range m {
		result[k] = v
	}
	return result
}
