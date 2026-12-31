package consultation

import (
	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain/authorization"

	"github.com/labstack/echo/v5"
	echomiddleware "github.com/labstack/echo/v5/middleware"
)

func (h *Handler) RegisterRoutes(group *echo.Group, permissions *authorization.Permissions) {
	group.POST("/:id/dispute", h.OpenDispute, middleware.RequirePermission(permissions, authorization.DisputesCreateOwn), echomiddleware.BodyLimit(1<<20))
	group.GET("", h.List, middleware.RequirePermission(permissions, authorization.ConsultationsReadOwn))
	group.GET("/:id", h.Get, middleware.RequirePermission(permissions, authorization.ConsultationsReadOwn))
	group.POST("/:id/conduct", h.Conduct, middleware.RequirePermission(permissions, authorization.ConsultationsConductOwn))
	group.POST("/:id/confirm", h.Confirm, middleware.RequirePermission(permissions, authorization.ConsultationsConfirmOwn))
	group.POST("/:id/cancel", h.Cancel, middleware.RequirePermission(permissions, authorization.ConsultationsCancelOwn))
	group.POST("/:id/progress", h.Progress, middleware.RequirePermission(permissions, authorization.ConsultationsProgressOwn))
}
