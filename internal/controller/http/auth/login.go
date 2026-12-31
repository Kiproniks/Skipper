package auth

import (
	"net/http"

	domainauth "skipper-backend/internal/domain/auth"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Login(c *echo.Context) error {
	var request LoginRequest

	err := c.Bind(&request)
	if err != nil {
		return echo.NewHTTPError(
			http.StatusBadRequest,
			"invalid request body",
		).Wrap(err)
	}

	input := domainauth.LoginInput{
		Email:    request.Email,
		Password: request.Password,
		Device:   parseDevice(c.Request().UserAgent()),
	}

	output, err := h.service.Login(c.Request().Context(), input)
	if err != nil {
		return err
	}

	c.SetCookie(&http.Cookie{
		Name:     "skipper_refresh_token",
		Value:    output.RefreshToken,
		Path:     "/auth",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  output.RefreshExpiresAt,
	})

	return c.JSON(http.StatusOK, LoginResponse{
		AccessToken: output.AccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int(output.AccessExpiresIn.Seconds()),
	})
}
