package consultation

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Conduct(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	item, err := h.service.Conduct(c.Request().Context(), c.Param("id"), actor.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, consultationToResponse(*item))
}

func (h *Handler) Confirm(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	item, err := h.service.Confirm(c.Request().Context(), c.Param("id"), actor.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, consultationToResponse(*item))
}
