package consultationoffer

import (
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
	var request CreateRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}
	offer, err := h.service.Create(c.Request().Context(), createToInput(request, actor.UserID))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, offerToResponse(*offer))
}
