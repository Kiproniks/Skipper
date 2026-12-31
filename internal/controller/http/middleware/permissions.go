package middleware

import (
	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/authorization"

	"github.com/labstack/echo/v5"
)

func RequirePermission(permissions *authorization.Permissions, permission string) echo.MiddlewareFunc {
	return RequireAnyPermission(permissions, permission)
}

func RequireAnyPermission(permissions *authorization.Permissions, required ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			actor, ok := GetAuthUser(c)
			if !ok {
				return domain.ErrUnauthorized
			}
			for _, permission := range required {
				if permissions.Allows(actor.Role, permission) {
					return next(c)
				}
			}

			return domain.ErrForbidden
		}
	}
}
