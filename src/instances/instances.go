package instances

import (
	"database/sql"
	"log/slog"

	bo "github.com/ddm-architecture/go-shared/bootstrap"
)

var instance *AuthDependencies

// AuthDependencies represents the dependencies required by the auth module.
type AuthDependencies struct {
	DB        *sql.DB
	Logger    *slog.Logger
	Validator *bo.CustomValidator
}

// Init initializes the module dependencies.
func Init(dependencies AuthDependencies) {
	instance = &dependencies
}

// GetDatabaseInstance returns the database instance.
func GetDatabaseInstance() *sql.DB {
	return instance.DB
}

// GetLoggerInstance returns the logger instance.
func GetLoggerInstance() *slog.Logger {
	return instance.Logger
}

// GetValidatorsInstance returns the validator instance.
func GetValidatorsInstance() *bo.CustomValidator {
	return instance.Validator
}
