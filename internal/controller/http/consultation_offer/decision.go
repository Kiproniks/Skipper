package consultationoffer

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Accept(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	offer, err := h.service.Accept(c.Request().Context(), c.Param("id"), actor.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, offerToResponse(*offer))
}

func (h *Handler) Reject(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	offer, err := h.service.Reject(c.Request().Context(), c.Param("id"), actor.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, offerToResponse(*offer))
}
