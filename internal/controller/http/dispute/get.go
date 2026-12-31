package dispute

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/authorization"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Get(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	canReadAny := h.permissions.Allows(actor.Role, authorization.DisputesReadAny)
	item, err := h.service.Get(c.Request().Context(), actor.UserID, canReadAny, c.Param("id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, disputeToResponse(*item, actor.UserID))
}
