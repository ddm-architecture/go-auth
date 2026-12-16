package services

import (
	"context"
	"fmt"

	sc "github.com/ddm-architecture/go-auth/src/api/schemas"
)

// SignIn godoc
func (s *ServiceImpl) SignIn(ctx context.Context, email string) (*sc.UserResponse, error) {
	// Read user by email
	user, err := s.repository.ReadUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	// Generate token simulation
	token := fmt.Sprintf("demo-token-%d", user.ID)
	// Return user response
	return &sc.UserResponse{
		Token: token,
	}, nil
}
