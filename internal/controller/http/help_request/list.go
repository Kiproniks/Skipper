package helprequest

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/authorization"

	"github.com/labstack/echo/v5"
)

func (h *Handler) List(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	canReadOpen := h.permissions.Allows(actor.Role, authorization.HelpRequestsReadOpen)
	items, err := h.service.List(c.Request().Context(), actor.UserID, canReadOpen)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, listToResponse(items))
}
