package interfaces

import (
	"context"

	mo "github.com/ddm-architecture/go-auth/src/models"
)

// Repository godoc
type Repository interface {
	ReadUserByEmail(ctx context.Context, email string) (*mo.User, error)
}
