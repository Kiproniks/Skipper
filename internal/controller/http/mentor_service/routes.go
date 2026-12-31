package mentorservice

import (
	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain/authorization"

	"github.com/labstack/echo/v5"
)

func (h *Handler) RegisterRoutes(public, authenticated *echo.Group, permissions *authorization.Permissions) {
	manageServices := middleware.RequirePermission(permissions, authorization.MentorServicesManageOwn)
	authenticated.POST("", h.CreateService, manageServices)
	authenticated.GET("", h.ListServices, manageServices)
	public.GET("/:id", h.GetService)
	authenticated.PATCH("/:id", h.PatchService, manageServices)
	authenticated.DELETE("/:id", h.ArchiveService, manageServices)
}
