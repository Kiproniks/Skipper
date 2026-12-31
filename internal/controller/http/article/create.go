package article

import (
	"fmt"
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Create(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	var request WriteRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}
	input, err := createToInput(actor.UserID, request)
	if err != nil {
		return err
	}
	item, err := h.service.Create(c.Request().Context(), input)
	if err != nil {
		return err
	}
	c.Response().Header().Set(echo.HeaderLocation, fmt.Sprintf("/api/articles/%d", item.ID))
	return c.JSON(http.StatusCreated, articleToResponse(item))
}
