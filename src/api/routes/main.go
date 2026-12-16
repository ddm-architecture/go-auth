package routes

import (
	co "github.com/ddm-architecture/go-auth/src/api/controllers"

	"github.com/labstack/echo/v5"
)

// Routes godoc
type Routes struct {
	router     *echo.Echo
	controller *co.Controller
}

// NewRoutes godoc
func NewRoutes(router *echo.Echo, controller *co.Controller) *Routes {
	// Return routes instance
	return &Routes{
		router:     router,
		controller: controller,
	}
}
