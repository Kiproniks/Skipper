package helprequest

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/authorization"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Get(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	canReadOpen := h.permissions.Allows(actor.Role, authorization.HelpRequestsReadOpen)
	item, err := h.service.Get(c.Request().Context(), actor.UserID, canReadOpen, c.Param("id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, helpRequestToResponse(*item))
}
