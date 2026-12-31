package middleware

import "github.com/labstack/echo/v5"

func OptionalAuth(auth echo.MiddlewareFunc) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		authenticated := auth(next)
		return func(c *echo.Context) error {
			if len(c.Request().Header.Values("Authorization")) == 0 {
				return next(c)
			}
			return authenticated(c)
		}
	}
}
