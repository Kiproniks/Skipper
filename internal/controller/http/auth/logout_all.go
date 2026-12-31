package auth

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) LogoutAll(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	err := h.service.LogoutAll(c.Request().Context(), actor.UserID)
	if err != nil {
		return err
	}

	h.clearRefreshCookie(c)

	return c.NoContent(http.StatusNoContent)
}
