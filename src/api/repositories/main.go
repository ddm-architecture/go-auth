package repositories

import (
	"database/sql"
	"log/slog"

	in "github.com/ddm-architecture/go-auth/src/api/interfaces"
	is "github.com/ddm-architecture/go-auth/src/instances"
)

// RepositoryImpl godoc
type RepositoryImpl struct {
	logger *slog.Logger
	db     *sql.DB
}

// NewRepository godoc
func NewRepository() in.Repository {
	logger := is.GetLoggerInstance().With("component", "repositories")
	return &RepositoryImpl{
		logger: logger,
		db:     is.GetDatabaseInstance(),
	}
}
