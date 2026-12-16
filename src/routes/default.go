package routes

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

// LoadDefaultRoutes loads the default routes.
func LoadDefaultRoutes(router *echo.Echo) {
	// Load the default routes
	router.GET("/", func(ctx *echo.Context) error {
		return ctx.JSON(http.StatusOK, map[string]string{
			"message": "Hello, World!",
		})
	})
	// Set health check route
	router.GET("/health", func(ctx *echo.Context) error {
		return ctx.JSON(http.StatusOK, map[string]string{
			"status": "ok",
		})
	})
}
