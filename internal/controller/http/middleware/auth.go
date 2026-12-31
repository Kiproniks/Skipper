package middleware

import (
	"strings"
	"time"

	"skipper-backend/internal/domain"
	jwtservice "skipper-backend/pkg/jwt"

	"github.com/labstack/echo/v5"
)

type AuthenticatedUser struct {
	UserID          uint
	Role            string
	AccessExpiresAt time.Time
}

func GetAuthUser(c *echo.Context) (AuthenticatedUser, bool) {
	user, ok := c.Get("auth_user").(AuthenticatedUser)
	return user, ok
}

func NewAuthMiddleware(tokens *jwtservice.TokenService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			bearer := c.Request().Header.Get("Authorization")
			parts := strings.Fields(bearer)

			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				return domain.ErrUnauthorized
			}

			token := parts[1]

			claims, err := tokens.ParseAccessToken(token)
			if err != nil {
				return domain.ErrUnauthorized
			}

			c.Set("auth_user", AuthenticatedUser{
				UserID:          claims.UserID,
				Role:            claims.Role,
				AccessExpiresAt: claims.ExpiresAt.Time,
			})

			return next(c)
		}
	}
}
