package helprequest

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Patch(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	var request PatchRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}
	input, err := patchToInput(actor.UserID, c.Param("id"), request)
	if err != nil {
		return err
	}
	item, err := h.service.Patch(c.Request().Context(), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, helpRequestToResponse(*item))
}
