package routes

import (
	"github.com/labstack/echo/v5"
)

// LoadRoutes loads the application routes.
func LoadRoutes(router *echo.Echo) {
	LoadDefaultRoutes(router)
	LoadAuthRoutes(router)
}
