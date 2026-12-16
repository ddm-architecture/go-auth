package config

// Config is the configuration for the server.
type Config struct {
	/* Environment */
	Env      string
	Port     string
	LogLevel string

	/* Database */
	DBConnection string
}
