// internal/validator/validator.go
package validator

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

// CustomValidator wraps go-playground/validator for Echo
// This enables automatic validation in handlers
type CustomValidator struct {
	validator *validator.Validate
}

// NewCustomValidator creates a new validator instance with custom rules
func NewCustomValidator() *CustomValidator {
	v := validator.New()

	// Register custom validation functions
	// These extend the built-in validation rules
	v.RegisterValidation("username", validateUsername)
	v.RegisterValidation("strongpass", validateStrongPassword)
	v.RegisterValidation("phone", validatePhone)

	return &CustomValidator{validator: v}
}

// Validate implements echo.Validator interface
// This method is called when you use c.Validate() in handlers
func (cv *CustomValidator) Validate(i interface{}) error {
	if err := cv.validator.Struct(i); err != nil {
		// Convert validation errors to a user-friendly format
		return formatValidationErrors(err)
	}
	return nil
}

// formatValidationErrors converts validator errors to Echo HTTP errors
func formatValidationErrors(err error) error {
	// Type assert to get validation errors
	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	// Build a map of field errors
	errors := make(map[string]string)
	for _, e := range validationErrors {
		field := strings.ToLower(e.Field())
		errors[field] = formatFieldError(e)
	}

	return echo.NewHTTPError(http.StatusBadRequest, map[string]interface{}{
		"error":   "validation failed",
		"details": errors,
	})
}

// formatFieldError creates a human-readable error message
func formatFieldError(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "this field is required"
	case "email":
		return "invalid email format"
	case "min":
		return "value is too short"
	case "max":
		return "value is too long"
	case "gte":
		return "value is too small"
	case "lte":
		return "value is too large"
	case "oneof":
		return "value must be one of: " + e.Param()
	case "username":
		return "username can only contain letters, numbers, and underscores"
	case "strongpass":
		return "password must contain uppercase, lowercase, number, and special character"
	default:
		return "invalid value"
	}
}

// Custom validation functions

// validateUsername checks if the username format is valid
func validateUsername(fl validator.FieldLevel) bool {
	username := fl.Field().String()
	// Username: 3-20 chars, alphanumeric and underscore only
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9_]{3,20}$`, username)
	return matched
}

// validateStrongPassword checks password strength
func validateStrongPassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()

	// Check minimum length
	if len(password) < 8 {
		return false
	}

	// Check for required character types
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasNumber := regexp.MustCompile(`[0-9]`).MatchString(password)
	hasSpecial := regexp.MustCompile(`[!@#$%^&*(),.?":{}|<>]`).MatchString(password)

	return hasUpper && hasLower && hasNumber && hasSpecial
}

// validatePhone validates phone number format
func validatePhone(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	// Simple phone validation: 10-15 digits, optional + prefix
	matched, _ := regexp.MatchString(`^\+?[0-9]{10,15}$`, phone)
	return matched
}
