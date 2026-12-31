package http

import (
	"context"
	"fmt"
	"time"

	"github.com/labstack/echo/v5"
)

func StartServer(ctx context.Context, router *echo.Echo, address string) error {
	err := (echo.StartConfig{Address: address, GracefulTimeout: 30 * time.Second}).Start(ctx, router)
	if err != nil {
		return fmt.Errorf("start HTTP server: %w", err)
	}

	return nil
}
