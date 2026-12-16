package interfaces

import (
	"context"
)

// Repository godoc
type Repository interface {
	ReadUserIDByEmail(ctx context.Context, email string) (int64, error)
}
