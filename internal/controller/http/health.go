package http

import (
	nethttp "net/http"
	"skipper-backend/internal/domain/health"

	"github.com/labstack/echo/v5"
)

func registerHealthRoutes(e *echo.Echo, checker health.Postgres) {
	e.GET("/health", func(c *echo.Context) error {
		return healthCheck(c, checker)
	})
}

func healthCheck(c *echo.Context, checker health.Postgres) error {
	err := health.Healthcheck(c.Request().Context(), checker)
	if err != nil {
		return c.JSON(nethttp.StatusServiceUnavailable, ErrorResponse{
			Error: ErrorDetails{
				Code:    "service_unavailable",
				Message: "Service unavailable",
			},
		})
	}

	return c.JSON(nethttp.StatusOK, map[string]string{
		"status": "ok",
	})
}
