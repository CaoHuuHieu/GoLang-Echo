// internal/handler/routes.go
package handler

import (
	"github.com/labstack/echo/v4"
)

// SetupRoutes configures all application routes
// Organizing routes in a separate function improves maintainability
func SetupRoutes(e *echo.Echo) {
	// API versioning using route groups
	// Groups allow you to apply common prefixes and middleware
	v1 := e.Group("/api/v1")

	// User routes with RESTful conventions
	users := v1.Group("/users")
	users.GET("", listUsers)         // GET /api/v1/users
	users.POST("", createUser)       // POST /api/v1/users
	users.GET("/:id", getUser)       // GET /api/v1/users/:id
	users.PUT("/:id", updateUser)    // PUT /api/v1/users/:id
	users.DELETE("/:id", deleteUser) // DELETE /api/v1/users/:id
}
