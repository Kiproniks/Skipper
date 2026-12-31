package article

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"

	"github.com/labstack/echo/v5"
)

func (h *Handler) List(c *echo.Context) error {
	actor, _ := middleware.GetAuthUser(c)
	var request ListRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}
	items, err := h.service.List(c.Request().Context(), listToInput(actor.UserID, request))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, listToResponse(items))
}
