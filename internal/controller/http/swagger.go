package http

import (
	"skipper-backend/docs"

	"github.com/labstack/echo/v5"
)

func registerSwaggerRoutes(e *echo.Echo) {
	e.GET("/docs", func(c *echo.Context) error {
		return c.FileFS("swagger.html", docs.Files)
	})

	e.GET("/docs/openapi.yaml", func(c *echo.Context) error {
		return c.FileFS("openapi.yaml", docs.Files)
	})
}
