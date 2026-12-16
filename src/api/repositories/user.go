package repositories

import (
	"context"
	"database/sql"
	"errors"

	er "github.com/ddm-architecture/go-shared/errors"
)

// ReadUserIDByEmail returns a user ID by email.
func (r *RepositoryImpl) ReadUserIDByEmail(ctx context.Context, email string) (int64, error) {
	var id int64

	query := `
		SELECT id
		FROM users
		WHERE email = ?
	`

	err := r.db.QueryRowContext(ctx, query, email).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, er.ErrNotFound
		}

		r.logger.Error("failed to read user ID by email",
			"error", err,
		)
		return 0, err
	}

	return id, nil
}
