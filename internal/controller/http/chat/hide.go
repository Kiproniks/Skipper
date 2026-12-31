package chat

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Hide(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	err := h.service.Hide(c.Request().Context(), c.Param("id"), actor.UserID)
	if err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}
