package auth

import (
	"net/http"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Refresh(c *echo.Context) error {
	cookie, err := c.Cookie("skipper_refresh_token")
	if err != nil {
		return domain.ErrInvalidRefreshToken
	}

	output, err := h.service.Refresh(
		c.Request().Context(),
		cookie.Value,
	)
	if err != nil {
		return err
	}

	c.SetCookie(&http.Cookie{
		Name:     "skipper_refresh_token",
		Value:    output.RefreshToken,
		Path:     "/auth",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  output.RefreshExpiresAt,
	})

	return c.JSON(http.StatusOK, LoginResponse{
		AccessToken: output.AccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int(output.AccessExpiresIn.Seconds()),
	})
}
