package review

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
	canReadAny := h.permissions.Allows(actor.Role, authorization.ReportsReadAny)
	item, err := h.service.Get(c.Request().Context(), actor.UserID, canReadAny, c.Param("id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, reviewToResponse(item))
}

func (h *Handler) Update(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	var request UpdateRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}
	input, err := updateToInput(request)
	if err != nil {
		return err
	}
	item, err := h.service.Update(c.Request().Context(), actor.UserID, c.Param("id"), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, reviewToResponse(item))
}
