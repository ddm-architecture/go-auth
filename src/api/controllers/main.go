package controllers

import (
	in "github.com/ddm-architecture/go-auth/src/api/interfaces"
	is "github.com/ddm-architecture/go-auth/src/instances"

	bo "github.com/ddm-architecture/go-shared/bootstrap"
)

// Controller godoc
type Controller struct {
	service   in.Service
	validator *bo.CustomValidator
}

// NewController godoc
func NewController(service in.Service) *Controller {
	return &Controller{
		service:   service,
		validator: is.GetValidatorsInstance(),
	}
}
