package consultation

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Cancel(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	var request CancelRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}

	item, err := h.service.Cancel(c.Request().Context(), cancelToInput(request, c.Param("id"), actor.UserID))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, consultationToResponse(*item))
}
