// internal/middleware/jwt.go
package middleware

import (
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
)

// JWTCustomClaims defines custom JWT claims structure
// Embedding jwt.RegisteredClaims includes standard claims
type JWTCustomClaims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// JWTSecret should be loaded from environment in production
var JWTSecret = []byte("your-256-bit-secret")

// SetupJWT configures JWT authentication middleware
func SetupJWT(e *echo.Echo) echo.MiddlewareFunc {
	// Configure JWT middleware with custom settings
	config := echojwt.Config{
		// NewClaimsFunc creates a new claims instance for parsing
		NewClaimsFunc: func(c echo.Context) jwt.Claims {
			return new(JWTCustomClaims)
		},
		// SigningKey is used to validate the token signature
		SigningKey: JWTSecret,
		// TokenLookup specifies where to find the token
		// Format: "<source>:<name>" or multiple sources separated by comma
		TokenLookup: "header:Authorization:Bearer ,cookie:token",
		// ErrorHandler customizes error responses
		ErrorHandler: func(c echo.Context, err error) error {
			return echo.NewHTTPError(http.StatusUnauthorized, "invalid or expired token")
		},
		// SuccessHandler runs after successful token validation
		SuccessHandler: func(c echo.Context) {
			// Token is valid, you can add custom logic here
		},
	}

	return echojwt.WithConfig(config)
}

// GenerateToken creates a new JWT token for a user
// Call this after successful authentication
func GenerateToken(userID int64, username, role string) (string, error) {
	// Create claims with user information and expiration
	claims := &JWTCustomClaims{
		UserID:   userID,
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "echo-rest-api",
			Subject:   username,
		},
	}

	// Create token with claims and sign it
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(JWTSecret)
}

// GetUserFromToken extracts user claims from the JWT in context
// Use this in handlers to access authenticated user info
func GetUserFromToken(c echo.Context) (*JWTCustomClaims, error) {
	// Get the token from context (set by JWT middleware)
	token, ok := c.Get("user").(*jwt.Token)
	if !ok {
		return nil, echo.NewHTTPError(http.StatusUnauthorized, "missing token")
	}

	// Extract and return claims
	claims, ok := token.Claims.(*JWTCustomClaims)
	if !ok {
		return nil, echo.NewHTTPError(http.StatusUnauthorized, "invalid claims")
	}

	return claims, nil
}
