package mentorservice

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) CreateService(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	var request CreateServiceRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}

	service, err := h.service.CreateService(c.Request().Context(), createServiceToInput(actor.UserID, request))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, serviceToResponse(service))
}
