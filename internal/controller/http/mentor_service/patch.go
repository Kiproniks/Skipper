package mentorservice

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) PatchService(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	var request PatchServiceRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}

	input := patchServiceToInput(actor.UserID, c.Param("id"), request)
	service, err := h.service.PatchService(c.Request().Context(), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, serviceToResponse(service))
}
