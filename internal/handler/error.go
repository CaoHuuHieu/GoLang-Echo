package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// APIError represents a structured API error response
type APIError struct {
	Code       int         `json:"code"`
	Message    string      `json:"message"`
	Details    interface{} `json:"details,omitempty"`
	RequestID  string      `json:"request_id,omitempty"`
	StatusText string      `json:"status_text"`
}

func (e *APIError) Error() string {
	return e.Message
}

// CustomHTTPErrorHandler provides consistent error responses
// Register this to handle all errors uniformly across the API
func CustomHTTPErrorHandler(err error, c echo.Context) {
	// Get request ID for tracing
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)

	// Default error values
	code := http.StatusInternalServerError
	message := "Internal Server Error"
	var details interface{}

	// Handle different error types
	switch e := err.(type) {
	case *echo.HTTPError:
		// Echo HTTP errors (from echo.NewHTTPError)
		code = e.Code
		message = formatMessage(e.Message)
		if e.Internal != nil {
			details = e.Internal.Error()
		}
	case *APIError:
		// Custom API errors
		code = e.Code
		message = e.Message
		details = e.Details
	default:
		// Generic errors - don't expose internal details in production
		if c.Echo().Debug {
			message = err.Error()
		}
	}

	// Build error response
	response := APIError{
		Code:       code,
		Message:    message,
		Details:    details,
		RequestID:  requestID,
		StatusText: http.StatusText(code),
	}

	// Log the error for debugging
	c.Logger().Errorf("Error: %v, Request ID: %s, Path: %s",
		err, requestID, c.Request().URL.Path)

	// Send JSON response
	// Check if response was already committed
	if !c.Response().Committed {
		if c.Request().Method == http.MethodHead {
			err = c.NoContent(code)
		} else {
			err = c.JSON(code, response)
		}
		if err != nil {
			c.Logger().Error(err)
		}
	}
}

// formatMessage converts error message to string
func formatMessage(message interface{}) string {
	switch m := message.(type) {
	case string:
		return m
	case error:
		return m.Error()
	default:
		return "An error occurred"
	}
}

// Common error constructors for consistent error creation

// NewNotFoundError creates a 404 error
func NewNotFoundError(resource string) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusNotFound,
		resource+" not found")
}

// NewValidationError creates a 400 error for validation failures
func NewValidationError(details interface{}) *echo.HTTPError {
	err := echo.NewHTTPError(http.StatusBadRequest, "Validation failed")
	err.Internal = nil
	return err
}

// NewUnauthorizedError creates a 401 error
func NewUnauthorizedError(message string) *echo.HTTPError {
	if message == "" {
		message = "Unauthorized"
	}
	return echo.NewHTTPError(http.StatusUnauthorized, message)
}

// NewForbiddenError creates a 403 error
func NewForbiddenError(message string) *echo.HTTPError {
	if message == "" {
		message = "Access denied"
	}
	return echo.NewHTTPError(http.StatusForbidden, message)
}

// NewConflictError creates a 409 error
func NewConflictError(message string) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusConflict, message)
}
