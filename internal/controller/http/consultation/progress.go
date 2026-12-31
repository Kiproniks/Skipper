package consultation

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Progress(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	var request ProgressRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}

	item, err := h.service.Progress(c.Request().Context(), progressToInput(request, c.Param("id"), actor.UserID))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, consultationToResponse(*item))
}
