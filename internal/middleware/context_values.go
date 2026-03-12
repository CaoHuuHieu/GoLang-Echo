// internal/middleware/context_values.go
package middleware

import (
	"time"

	"github.com/labstack/echo/v4"
)

// ContextKeys for type-safe context value access
const (
    ContextKeyRequestID    = "request_id"
    ContextKeyRequestStart = "request_start"
    ContextKeyUserID       = "user_id"
    ContextKeyTenantID     = "tenant_id"
)

// RequestContextMiddleware adds common values to the request context
func RequestContextMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
    return func(c echo.Context) error {
        // Record request start time for latency tracking
        c.Set(ContextKeyRequestStart, time.Now())

        // Generate or extract request ID
        requestID := c.Request().Header.Get("X-Request-ID")
        if requestID == "" {
            requestID = generateRequestID()
        }
        c.Set(ContextKeyRequestID, requestID)

        // Set request ID in response header for client reference
        c.Response().Header().Set("X-Request-ID", requestID)

        // Extract tenant ID for multi-tenant applications
        tenantID := c.Request().Header.Get("X-Tenant-ID")
        if tenantID != "" {
            c.Set(ContextKeyTenantID, tenantID)
        }

        return next(c)
    }
}

// Helper functions for accessing context values

// GetRequestID retrieves the request ID from context
func GetRequestID(c echo.Context) string {
    if id, ok := c.Get(ContextKeyRequestID).(string); ok {
        return id
    }
    return ""
}

// GetRequestDuration calculates request duration
func GetRequestDuration(c echo.Context) time.Duration {
    if start, ok := c.Get(ContextKeyRequestStart).(time.Time); ok {
        return time.Since(start)
    }
    return 0
}

// GetTenantID retrieves the tenant ID for multi-tenant apps
func GetTenantID(c echo.Context) string {
    if id, ok := c.Get(ContextKeyTenantID).(string); ok {
        return id
    }
    return ""
}

// generateRequestID creates a unique request identifier
func generateRequestID() string {
    // In production, use a proper UUID library
    return time.Now().Format("20060102150405.000000")
}