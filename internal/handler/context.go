// internal/handler/context.go
package handler

import (
	"github.com/labstack/echo/v4"
)

// CustomContext extends Echo's context with application-specific methods
// This provides a clean API for common operations across handlers
type CustomContext struct {
	echo.Context
	UserID    int64
	Username  string
	Role      string
	RequestID string
}

// GetUserID returns the authenticated user's ID
func (c *CustomContext) GetUserID() int64 {
	return c.UserID
}

// IsAdmin checks if the current user has admin role
func (c *CustomContext) IsAdmin() bool {
	return c.Role == "admin"
}

// HasRole checks if the user has a specific role
func (c *CustomContext) HasRole(role string) bool {
	return c.Role == role
}

// Success sends a successful JSON response
func (c *CustomContext) Success(data interface{}) error {
	return c.JSON(200, map[string]interface{}{
		"success": true,
		"data":    data,
	})
}

// Paginate sends a paginated response
func (c *CustomContext) Paginate(data interface{}, total, page, limit int) error {
	return c.JSON(200, map[string]interface{}{
		"success": true,
		"data":    data,
		"pagination": map[string]int{
			"total":       total,
			"page":        page,
			"limit":       limit,
			"total_pages": (total + limit - 1) / limit,
		},
	})
}

// CustomContextMiddleware creates the custom context for each request
func CustomContextMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Create custom context wrapping the original
		cc := &CustomContext{
			Context:   c,
			RequestID: c.Response().Header().Get(echo.HeaderXRequestID),
		}

		// If user is authenticated, populate user info
		// This would typically come from JWT claims
		if user := c.Get("user"); user != nil {
			// Extract user info from JWT or session
			cc.UserID = 1        // From JWT claims
			cc.Username = "john" // From JWT claims
			cc.Role = "admin"    // From JWT claims
		}

		return next(cc)
	}
}

// Example handler using custom context
func getUserProfile(c echo.Context) error {
	// Type assert to custom context
	cc, ok := c.(*CustomContext)
	if !ok {
		return echo.NewHTTPError(500, "invalid context")
	}

	// Use custom context methods
	if !cc.IsAdmin() {
		// Non-admins can only view their own profile
	}

	profile := map[string]interface{}{
		"id":         cc.GetUserID(),
		"username":   cc.Username,
		"role":       cc.Role,
		"request_id": cc.RequestID,
	}

	return cc.Success(profile)
}
