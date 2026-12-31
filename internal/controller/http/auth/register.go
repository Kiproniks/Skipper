package auth

import (
	"net/http"

	domainauth "skipper-backend/internal/domain/auth"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Register(c *echo.Context) error {
	var request RegisterRequest

	err := c.Bind(&request)
	if err != nil {
		return echo.NewHTTPError(
			http.StatusBadRequest,
			"invalid request body",
		).Wrap(err)
	}

	input := domainauth.RegisterInput{
		Name:     request.Name,
		LastName: request.LastName,
		Email:    request.Email,
		Password: request.Password,
	}

	err = h.service.Register(c.Request().Context(), input)
	if err != nil {
		return err
	}

	return c.NoContent(http.StatusCreated)
}
