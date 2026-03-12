// internal/handler/user.go
package handler

import (
	"net/http"

	repository "github.com/caohuuhieu/rsf-project/internal/repository"
	"github.com/labstack/echo/v4"
)

// getUser demonstrates extracting and validating path parameters
// Path parameters are defined with :paramName in the route
func getUser(c echo.Context) error {
	id := c.Param("id")

	// Validate ID format
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "user ID is required")
	}

	// Simulate database lookup
	user, err := repository.FindUserByID(id)
	if err != nil {
		// Return appropriate error based on type
		if err == repository.ErrNotFound {
			return NewNotFoundError("User")
		}
		// Internal errors - don't expose details
		return echo.NewHTTPError(http.StatusInternalServerError,
			"failed to fetch user")
	}

	return c.JSON(http.StatusOK, user)
}

// getProductsByCategory shows using named path parameters
func getProductsByCategory(c echo.Context) error {
	// Category is a string parameter, no conversion needed
	category := c.Param("category")

	// Validate the category parameter
	validCategories := map[string]bool{
		"electronics": true,
		"clothing":    true,
		"books":       true,
	}

	if !validCategories[category] {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid category")
	}

	products := []map[string]interface{}{
		{"id": 1, "name": "Product 1", "category": category},
		{"id": 2, "name": "Product 2", "category": category},
	}

	return c.JSON(http.StatusOK, products)
}

func listUsers(c echo.Context) error {
	users := []map[string]interface{}{
		{"id": 1, "name": "John Doe", "email": "john.doe@example.com"},
		{"id": 2, "name": "Jane Smith", "email": "jane.smith@example.com"},
	}

	return c.JSON(http.StatusOK, users)
}

// createUser demonstrates request binding with validation
func createUser(c echo.Context) error {
	// Create a new request instance
	req := new(CreateUserRequest)

	// Bind request data to struct
	// Echo automatically detects Content-Type and binds accordingly
	// Supports: JSON, XML, form data, query parameters
	if err := c.Bind(req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	// Validate the bound data
	// Validation is handled by a custom validator (see below)
	if err := c.Validate(req); err != nil {
		return err // Validator returns properly formatted error
	}

	// Process the validated request
	// In a real app, you would save to database here
	user := map[string]interface{}{
		"id":       1,
		"name":     req.Name,
		"email":    req.Email,
		"age":      req.Age,
		"role":     req.Role,
		"referral": req.Referral,
	}

	return c.JSON(http.StatusCreated, user)
}

func updateUser(c echo.Context) error {
	users := []map[string]interface{}{
		{"id": 1, "name": "John Doe", "email": "john.doe@example.com"},
		{"id": 2, "name": "Jane Smith", "email": "jane.smith@example.com"},
	}

	return c.JSON(http.StatusOK, users)
}

func deleteUser(c echo.Context) error {
	users := []map[string]interface{}{
		{"id": 1, "name": "John Doe", "email": "caohuuhieu12b8@gmail.com"},
	}
	return c.JSON(http.StatusOK, users)
}
