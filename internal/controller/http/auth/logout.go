package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Logout(c *echo.Context) error {
	cookie, err := c.Cookie("skipper_refresh_token")
	if err != nil && !errors.Is(err, http.ErrNoCookie) {
		return err
	}

	if cookie != nil {
		err := h.service.Logout(
			c.Request().Context(),
			cookie.Value,
		)
		if err != nil {
			return err
		}
	}

	h.clearRefreshCookie(c)

	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) clearRefreshCookie(c *echo.Context) {
	c.SetCookie(&http.Cookie{
		Name:     "skipper_refresh_token",
		Value:    "",
		Path:     "/auth",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0).UTC(),
	})
}
