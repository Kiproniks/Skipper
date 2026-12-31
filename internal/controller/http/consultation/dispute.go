package consultation

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) OpenDispute(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	var request OpenDisputeRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}
	input, err := openDisputeToInput(request)
	if err != nil {
		return err
	}
	item, err := h.service.OpenDispute(c.Request().Context(), actor.UserID, c.Param("id"), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, consultationToResponse(*item))
}
