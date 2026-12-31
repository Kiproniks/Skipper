package files

import (
	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain/authorization"

	"github.com/labstack/echo/v5"
)

func (h *Handler) RegisterRoutes(group *echo.Group) {
	group.GET("/:id/download-url", h.DownloadURL, middleware.RequireAnyPermission(
		h.permissions,
		authorization.MentorApplicationsReadOwn,
		authorization.MentorApplicationsReadAny,
	))
}
