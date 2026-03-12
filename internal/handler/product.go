// internal/handler/product.go
package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// PaginationParams represents pagination query parameters
// Using a struct makes it easier to manage multiple query params
type PaginationParams struct {
    Page     int    `query:"page"`
    Limit    int    `query:"limit"`
    Sort     string `query:"sort"`
    Order    string `query:"order"`
    Search   string `query:"search"`
}

// listProducts demonstrates various ways to handle query parameters
func listProducts(c echo.Context) error {
    // Method 1: Direct query parameter access
    // Use QueryParam for simple cases with individual parameters
    page := c.QueryParam("page")
    limit := c.QueryParam("limit")

    // QueryParams returns all query parameters as url.Values
    allParams := c.QueryParams()
    _ = allParams // Use as needed

    // Method 2: Bind query parameters to a struct
    // This is the recommended approach for multiple parameters
    params := new(PaginationParams)
    if err := c.Bind(params); err != nil {
        return echo.NewHTTPError(http.StatusBadRequest, "invalid query parameters")
    }

    // Set default values if not provided
    if params.Page == 0 {
        params.Page = 1
    }
    if params.Limit == 0 {
        params.Limit = 10
    }
    if params.Limit > 100 {
        params.Limit = 100  // Cap maximum limit
    }

    // Calculate offset for pagination
    offset := (params.Page - 1) * params.Limit

    // Build response with pagination metadata
    response := map[string]interface{}{
        "data": []map[string]interface{}{
            {"id": 1, "name": "Product 1"},
            {"id": 2, "name": "Product 2"},
        },
        "pagination": map[string]interface{}{
            "page":   params.Page,
            "limit":  params.Limit,
            "offset": offset,
            "total":  100,
        },
        "raw_page":  page,
        "raw_limit": limit,
    }

    return c.JSON(http.StatusOK, response)
}