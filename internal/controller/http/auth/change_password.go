package auth

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"
	domainauth "skipper-backend/internal/domain/auth"

	"github.com/labstack/echo/v5"
)

func (h *Handler) ChangePassword(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	var request ChangePasswordRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}
	err = h.service.ChangePassword(c.Request().Context(), domainauth.ChangePasswordInput{
		UserID:          actor.UserID,
		CurrentPassword: request.CurrentPassword,
		NewPassword:     request.NewPassword,
	})
	if err != nil {
		return err
	}

	h.clearRefreshCookie(c)
	return c.NoContent(http.StatusNoContent)
}
