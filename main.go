package auth

import (
	in "github.com/ddm-architecture/go-auth/src/instances"
	ro "github.com/ddm-architecture/go-auth/src/routes"

	"github.com/labstack/echo/v5"
)

// Dependencies represents the dependencies required by the auth module.
type Dependencies = in.AuthDependencies

// InitAuth initializes the auth module and registers its routes.
func InitAuth(router *echo.Echo, dependencies Dependencies) {
	// Initialize the instances
	in.Init(dependencies)
	// Load the routes
	ro.LoadAuthRoutes(router)
}
