package consultationoffer

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) List(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	offers, err := h.service.List(c.Request().Context(), actor.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, listToResponse(offers))
}

func (h *Handler) Get(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	offer, err := h.service.Get(c.Request().Context(), c.Param("id"), actor.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, offerToResponse(*offer))
}
