// cmd/server/main.go
package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	handler "github.com/caohuuhieu/rsf-project/internal/handler"
	customMiddleware "github.com/caohuuhieu/rsf-project/internal/middleware"
	validator "github.com/caohuuhieu/rsf-project/internal/validator"
)

func main() {
	// Create Echo instance
	e := echo.New()

	// Configure Echo
	e.Debug = os.Getenv("DEBUG") == "true"
	e.HideBanner = true

	// Register custom validator
	e.Validator = validator.NewCustomValidator()

	// Register custom error handler
	e.HTTPErrorHandler = handler.CustomHTTPErrorHandler

	// Global middleware stack - order matters!
	e.Use(middleware.RequestID())                    // Generate request IDs
	e.Use(customMiddleware.RequestContextMiddleware) // Add request context values
	e.Use(middleware.Logger())                       // Log requests
	e.Use(middleware.Recover())                      // Recover from panics
	e.Use(handler.CustomContextMiddleware)           // Create custom context

	// Security middleware
	e.Use(middleware.Secure())           // Security headers
	customMiddleware.SetupCORS(e)        // CORS configuration
	customMiddleware.SetupRateLimiter(e) // Rate limiting

	// Public routes (no authentication required)
	e.GET("/health", healthCheck)

	// Protected routes (authentication required)
	api := e.Group("/api/v1")
	api.Use(customMiddleware.SetupJWT(e)) // JWT authentication

	// Setup all API routes
	handler.SetupRoutes(e)

	// Start server with graceful shutdown
	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		if err := e.Start(":" + port); err != nil && err != http.ErrServerClosed {
			e.Logger.Fatal("shutting down the server")
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		e.Logger.Fatal(err)
	}
}

func healthCheck(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}
