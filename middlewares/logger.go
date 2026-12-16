package middlewares

import (
	"log/slog"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

// RequestLogger configures HTTP request logging.
func RequestLogger(logger *slog.Logger) echo.MiddlewareFunc {
	componentLogger := logger.With("component", "http")
	// Return the request logger middleware
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogMethod:    true,
		LogURIPath:   true,
		LogRoutePath: true,
		LogStatus:    true,
		LogLatency:   true,
		LogRemoteIP:  true,
		LogRequestID: true,
		HandleError:  true,
		LogValuesFunc: func(ctx *echo.Context, values middleware.RequestLoggerValues) error {
			componentLogger.Info("http request",
				"method", values.Method,
				"path", values.URIPath,
				"route", values.RoutePath,
				"status", values.Status,
				"latency", values.Latency,
				"ip", values.RemoteIP,
				"request_id", values.RequestID,
			)

			return nil
		},
	})
}
