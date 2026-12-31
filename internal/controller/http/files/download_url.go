package files

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/authorization"

	"github.com/labstack/echo/v5"
)

func (h *Handler) DownloadURL(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	canReadAny := h.permissions.Allows(actor.Role, authorization.MentorApplicationsReadAny)
	output, err := h.service.Download(c.Request().Context(), actor.UserID, canReadAny, c.Param("id"))
	if err != nil {
		return err
	}
	c.Response().Header().Set(echo.HeaderCacheControl, "no-store")
	return c.JSON(http.StatusOK, DownloadResponse{DownloadURL: output.URL, ExpiresAt: output.ExpiresAt})
}
