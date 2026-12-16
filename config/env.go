package config

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/joho/godotenv"
)

var (
	onceConfig     sync.Once
	instanceConfig *Config
	configInitErr  error
)

// InitConfig initializes the configuration for the application.
func InitConfig() (*Config, error) {
	onceConfig.Do(func() {
		instanceConfig, configInitErr = initConfig()
	})

	return instanceConfig, configInitErr
}

// initConfig initializes the configuration for the application.
func initConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}

	// Initialize the configuration instance
	config := &Config{
		/* Environment */
		Env:      strings.TrimSpace(os.Getenv("ENV")),
		Port:     strings.TrimSpace(os.Getenv("PORT")),
		LogLevel: strings.TrimSpace(os.Getenv("LOG_LEVEL")),

		/* Database */
		DBConnection: strings.TrimSpace(os.Getenv("DB_CONNECTION")),
	}

	// Response
	return config, nil
}

// GetConfigInstance returns the singleton instance of the configuration.
func GetConfigInstance() *Config {
	return instanceConfig
}
