package bootstrap

import (
	"context"
	"log/slog"

	cf "github.com/ddm-architecture/go-auth/config"

	bo "github.com/ddm-architecture/go-shared/bootstrap"
)

// Init initializes application dependencies.
func Init(config *cf.Config) (*slog.Logger, *bo.CustomValidator, error) {
	// Initialize logger
	logger, err := bo.InitLogger(config.LogLevel)
	if err != nil {
		return nil, nil, err
	}
	// Initialize the database
	if _, err := bo.InitDatabase(context.Background(), config.DBConnection); err != nil {
		logger.Error("error initializing database", "error", err)
		return nil, nil, err
	}
	// Initialize the validator
	validator, err := bo.InitValidators()
	if err != nil {
		return nil, nil, err
	}
	// Return the logger and the database instance
	return logger, validator, nil
}
