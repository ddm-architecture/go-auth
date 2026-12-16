package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	au "github.com/ddm-architecture/go-auth"
	bo "github.com/ddm-architecture/go-auth/bootstrap"
	cf "github.com/ddm-architecture/go-auth/config"

	sb "github.com/ddm-architecture/go-shared/bootstrap"
	mi "github.com/ddm-architecture/go-shared/middlewares"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {
	// Load configuration and environment variables
	config, err := cf.InitConfig()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}
	// Initialize the application
	logger, validator, err := bo.Init(config)
	if err != nil {
		log.Fatalf("error initializing application: %v", err)
	}
	// Build the HTTP router.
	router := buildRouter(logger)
	// Initialize the auth module
	au.InitAuth(router, au.Dependencies{
		DB:        sb.GetDatabaseInstance(),
		Logger:    logger,
		Validator: validator,
	})
	// Create an HTTP server with the configured router and timeouts
	server := &http.Server{
		Addr:              ":" + config.Port,
		Handler:           router,
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	// Channel to listen for OS signals for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	// Start the HTTP server in a separate goroutine
	go func() {
		// Log the server start with the configured port
		logger.Info("starting server", "addr", server.Addr)
		// Start the server and log any errors that occur
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("error starting server", "error", err)
			os.Exit(1)
		}
	}()
	// Wait for a shutdown signal
	<-quit
	logger.Info("shutdown signal received")
	// Create a context with timeout for the shutdown process
	ctxShutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// Attempt to gracefully shutdown the server
	if err := server.Shutdown(ctxShutdown); err != nil {
		logger.Error("server forced to shutdown", "error", err)
		os.Exit(1)
	}
	// Close database connections
	if err := sb.CloseDatabase(); err != nil {
		logger.Error("error closing database", "error", err)
		os.Exit(1)
	}
	// Final log before exiting
	logger.Info("server exiting")
}

// buildRouter creates the Echo router with global middlewares.
func buildRouter(logger *slog.Logger) *echo.Echo {
	// Create a new Echo router
	router := echo.New()
	// Set recovery middleware
	router.Use(middleware.Recover())
	// Set request ID middleware
	router.Use(middleware.RequestID())
	// Set Request Logger middleware
	router.Use(mi.RequestLogger(logger))
	// Set error handler middleware
	router.HTTPErrorHandler = mi.HTTPErrorHandler(logger)
	// Return the router
	return router
}
