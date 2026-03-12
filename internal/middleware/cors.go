// internal/middleware/cors.go
package middleware

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// SetupCORS configures Cross-Origin Resource Sharing
// CORS is essential for APIs consumed by web browsers
func SetupCORS(e *echo.Echo) {
    // Basic CORS configuration allowing all origins
    // Use this only for development or public APIs
    e.Use(middleware.CORS())

    // Production CORS configuration with specific origins
    // Always restrict origins in production environments
    e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
        // AllowOrigins specifies which domains can access the API
        AllowOrigins: []string{
            "https://yourdomain.com",
            "https://app.yourdomain.com",
        },
        // AllowMethods specifies allowed HTTP methods
        AllowMethods: []string{
            echo.GET,
            echo.POST,
            echo.PUT,
            echo.PATCH,
            echo.DELETE,
            echo.OPTIONS,
        },
        // AllowHeaders specifies allowed request headers
        AllowHeaders: []string{
            echo.HeaderOrigin,
            echo.HeaderContentType,
            echo.HeaderAccept,
            echo.HeaderAuthorization,
            "X-Request-ID",
        },
        // ExposeHeaders specifies headers accessible to the client
        ExposeHeaders: []string{
            "X-Total-Count",
            "X-Page-Count",
        },
        // AllowCredentials allows cookies and auth headers
        AllowCredentials: true,
        // MaxAge specifies how long preflight results are cached
        MaxAge: 86400,  // 24 hours
    }))
}