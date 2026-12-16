package services

import (
	"context"
	"fmt"

	sc "github.com/ddm-architecture/go-auth/src/api/schemas"
)

// SignIn godoc
func (s *ServiceImpl) SignIn(ctx context.Context, email string) (*sc.UserResponse, error) {
	// Read user by email
	userID, err := s.repository.ReadUserIDByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	// Generate token simulation
	token := fmt.Sprintf("demo-token-%d", userID)
	// Return user response
	return &sc.UserResponse{
		Token: token,
	}, nil
}
