package consultationoffer

import (
	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain/authorization"

	"github.com/labstack/echo/v5"
	echomiddleware "github.com/labstack/echo/v5/middleware"
)

func (h *Handler) RegisterRoutes(group *echo.Group, permissions *authorization.Permissions) {
	group.POST("", h.Create, middleware.RequirePermission(permissions, authorization.ConsultationOffersCreate), echomiddleware.BodyLimit(1<<20))
	group.GET("", h.List, middleware.RequirePermission(permissions, authorization.ConsultationOffersReadOwn))
	group.GET("/:id", h.Get, middleware.RequirePermission(permissions, authorization.ConsultationOffersReadOwn))
	group.POST("/:id/accept", h.Accept, middleware.RequirePermission(permissions, authorization.ConsultationOffersAcceptOwn))
	group.POST("/:id/reject", h.Reject, middleware.RequirePermission(permissions, authorization.ConsultationOffersRejectOwn))
}
