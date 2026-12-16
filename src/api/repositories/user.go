package repositories

import (
	"context"
	"database/sql"
	"errors"

	mo "github.com/ddm-architecture/go-auth/src/models"
	er "github.com/ddm-architecture/go-shared/errors"
)

// ReadUserByEmail returns a user by email.
func (r *RepositoryImpl) ReadUserByEmail(ctx context.Context, email string) (*mo.User, error) {
	var user mo.User

	query := `
		SELECT id, name, email, created_at
		FROM users
		WHERE email = ?
	`

	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, er.ErrNotFound
		}

		r.logger.Error("failed to read user by email",
			"error", err,
		)
		return nil, err
	}

	return &user, nil
}
