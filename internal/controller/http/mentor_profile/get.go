package profile

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

func (h *Handler) GetProfile(c *echo.Context) error {
	profile, err := h.service.GetProfile(c.Request().Context(), c.Param("id"))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, profileToResponse(profile))
}
