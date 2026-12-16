package services

import (
	in "github.com/ddm-architecture/go-auth/src/api/interfaces"
)

// ServiceImpl godoc
type ServiceImpl struct {
	repository in.Repository
}

// NewService godoc
func NewService(repository in.Repository) in.Service {
	// Return service instance
	return &ServiceImpl{
		repository: repository,
	}
}
