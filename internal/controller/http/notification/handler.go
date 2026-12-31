package notification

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
	var request ListRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}
	result, err := h.service.List(c.Request().Context(), actor.UserID, request.IsRead)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, listToResponse(*result))
}

func (h *Handler) SetRead(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	var request ReadRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}
	result, err := h.service.SetReadByID(c.Request().Context(), actor.UserID, c.Param("id"), request.IsRead)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, readToResponse(*result))
}

func (h *Handler) Delete(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	result, err := h.service.DeleteByID(c.Request().Context(), actor.UserID, c.Param("id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, deleteToResponse(*result))
}
