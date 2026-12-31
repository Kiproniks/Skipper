package dispute

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) List(c *echo.Context) error {
	return h.list(c, false)
}

func (h *Handler) ListAdmin(c *echo.Context) error {
	return h.list(c, true)
}

func (h *Handler) list(c *echo.Context, admin bool) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	items, err := h.service.List(c.Request().Context(), actor.UserID, admin, c.QueryParam("status"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, listToResponse(items, actor.UserID))
}
