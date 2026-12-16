package controllers

import (
	"net/http"

	sc "github.com/ddm-architecture/go-auth/src/api/schemas"

	he "github.com/ddm-architecture/go-shared/helpers"

	"github.com/labstack/echo/v5"
)

// SignIn godoc
func (c *Controller) SignIn(ctx *echo.Context) error {
	var request sc.UserRequest
	if err := he.BindRequest(ctx, c.validator, &request); err != nil {
		return err
	}
	response, err := c.service.SignIn(ctx.Request().Context(), request.Email)
	if err != nil {
		return err
	}
	return he.SuccessResponse(ctx, http.StatusOK, "Sign in successfully", response)
}
