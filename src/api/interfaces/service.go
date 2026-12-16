package interfaces

import (
	"context"

	sc "github.com/ddm-architecture/go-auth/src/api/schemas"
)

// Service godoc
type Service interface {
	SignIn(ctx context.Context, email string) (*sc.UserResponse, error)
}
