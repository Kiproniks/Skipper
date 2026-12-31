package user

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) GetUserInfo(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	user, err := h.service.GetUserInfo(c.Request().Context(), actor.UserID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, userToResponse(user))
}
