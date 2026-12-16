package routes

import (
	co "github.com/ddm-architecture/go-auth/src/api/controllers"
	rp "github.com/ddm-architecture/go-auth/src/api/repositories"
	ro "github.com/ddm-architecture/go-auth/src/api/routes"
	se "github.com/ddm-architecture/go-auth/src/api/services"

	"github.com/labstack/echo/v5"
)

// LoadAuthRoutes loads the auth routes.
func LoadAuthRoutes(router *echo.Echo) {
	// Create new repository
	repository := rp.NewRepository()
	// Create new service
	service := se.NewService(repository)
	// Create new controller
	controller := co.NewController(service)
	// Load the auth routes
	routes := ro.NewRoutes(router, controller)
	// Load the auth routes
	routes.LoadAuthRoutes()
}
