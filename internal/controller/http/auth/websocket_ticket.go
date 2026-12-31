package auth

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"
	domainauth "skipper-backend/internal/domain/auth"

	"github.com/labstack/echo/v5"
)

func (h *Handler) CreateWebSocketTicket(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	cookie, err := c.Cookie("skipper_refresh_token")
	if err != nil {
		return domain.ErrUnauthorized
	}

	output, err := h.service.CreateWebSocketTicket(c.Request().Context(), domainauth.CreateWebSocketTicketInput{
		UserID:          actor.UserID,
		AccessExpiresAt: actor.AccessExpiresAt,
		RefreshToken:    cookie.Value,
	})
	if err != nil {
		return err
	}

	c.Response().Header().Set("Cache-Control", "no-store")
	return c.JSON(http.StatusOK, websocketTicketToResponse(output))
}
