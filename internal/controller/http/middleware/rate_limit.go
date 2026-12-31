package middleware

import (
	"github.com/labstack/echo/v5"
	echomiddleware "github.com/labstack/echo/v5/middleware"
)

func NewIPRateLimiter(rate float64, burst int) echo.MiddlewareFunc {
	storeCfg := echomiddleware.RateLimiterMemoryStoreConfig{Rate: rate, Burst: burst}
	store := echomiddleware.NewRateLimiterMemoryStoreWithConfig(storeCfg)

	return echomiddleware.RateLimiter(store)
}
