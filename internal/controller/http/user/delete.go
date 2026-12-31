package user

import (
	"net/http"
	"time"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"
	domainuser "skipper-backend/internal/domain/user"

	"github.com/labstack/echo/v5"
)

func (h *Handler) DeleteUser(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	var request DeleteUserRequest
	err := c.Bind(&request)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body").Wrap(err)
	}

	err = h.service.DeleteUser(c.Request().Context(), domainuser.DeleteUserInput{
		UserID:          actor.UserID,
		CurrentPassword: request.CurrentPassword,
	})
	if err != nil {
		return err
	}

	c.SetCookie(&http.Cookie{
		Name:     "skipper_refresh_token",
		Value:    "",
		Path:     "/auth",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0).UTC(),
	})
	return c.NoContent(http.StatusNoContent)
}
