// internal/middleware/ratelimit.go
package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"golang.org/x/time/rate"
)

// SetupRateLimiter configures request rate limiting
// Rate limiting protects your API from abuse and ensures fair usage
func SetupRateLimiter(e *echo.Echo) {
	// Use Echo's built-in rate limiter middleware
	// This uses an in-memory store suitable for single-instance deployments
	e.Use(middleware.RateLimiter(middleware.NewRateLimiterMemoryStore(
		rate.Limit(20),
	)))
}

// SetupAdvancedRateLimiter provides more control over rate limiting
func SetupAdvancedRateLimiter(e *echo.Echo) {
	config := middleware.RateLimiterConfig{
		// Skipper defines a function to skip middleware
		Skipper: func(c echo.Context) bool {
			// Skip rate limiting for health checks
			return c.Path() == "/health"
		},
		// Store is the rate limiter backend
		Store: middleware.NewRateLimiterMemoryStore(rate.Limit(20)),
		// IdentifierExtractor determines the rate limit key
		IdentifierExtractor: func(c echo.Context) (string, error) {
			// Use API key if present, otherwise use IP
			apiKey := c.Request().Header.Get("X-API-Key")
			if apiKey != "" {
				return apiKey, nil
			}
			return c.RealIP(), nil
		},
		// ErrorHandler customizes the error response
		ErrorHandler: func(c echo.Context, err error) error {
			return c.JSON(http.StatusTooManyRequests, map[string]interface{}{
				"error":       "rate limit exceeded",
				"retry_after": "60 seconds",
			})
		},
		// DenyHandler is called when rate limit is exceeded
		DenyHandler: func(c echo.Context, identifier string, err error) error {
			return c.JSON(http.StatusTooManyRequests, map[string]interface{}{
				"error":      "too many requests",
				"identifier": identifier,
			})
		},
	}

	e.Use(middleware.RateLimiterWithConfig(config))
}
