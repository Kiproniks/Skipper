package auth

import (
	"net/http"
	"strconv"
	"time"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) ListSessions(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	var refreshToken string
	if cookie, err := c.Cookie("skipper_refresh_token"); err == nil {
		refreshToken = cookie.Value
	}

	sessions, err := h.service.ListSessions(c.Request().Context(), actor.UserID, refreshToken)
	if err != nil {
		return err
	}

	response := SessionsResponse{Sessions: make([]SessionResponse, len(sessions))}
	for i, session := range sessions {
		device := session.Device
		if device == "Unknown device" {
			device = "Неизвестное устройство"
		}
		response.Sessions[i] = SessionResponse{
			ID:         session.ID,
			Device:     device,
			CreatedAt:  session.CreatedAt,
			LastUsedAt: session.LastUsedAt,
			ExpiresAt:  session.ExpiresAt,
			IsCurrent:  session.IsCurrent,
		}
	}

	c.Response().Header().Set("Cache-Control", "no-store")

	return c.JSON(http.StatusOK, response)
}

func (h *Handler) DeleteSession(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	sessionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return &domain.FieldError{
			Err:    domain.ErrValidation,
			Fields: map[string]string{"id": "must be a positive BIGINT ID"},
		}
	}

	var refreshToken string
	if cookie, err := c.Cookie("skipper_refresh_token"); err == nil {
		refreshToken = cookie.Value
	}

	current, err := h.service.DeleteSession(c.Request().Context(), actor.UserID, sessionID, refreshToken)
	if err != nil {
		return err
	}
	if current {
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
	}

	return c.NoContent(http.StatusNoContent)
}
