package dispute

import (
	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain/authorization"

	"github.com/labstack/echo/v5"
	echomiddleware "github.com/labstack/echo/v5/middleware"
)

func (h *Handler) RegisterRoutes(own, admin, reviews *echo.Group) {
	own.GET("", h.List, middleware.RequirePermission(h.permissions, authorization.DisputesReadOwn))
	own.GET("/:id", h.Get, middleware.RequireAnyPermission(h.permissions, authorization.DisputesReadOwn, authorization.DisputesReadAny))
	admin.GET("", h.ListAdmin, middleware.RequirePermission(h.permissions, authorization.DisputesReadAny))
	admin.PATCH("/:id", h.Update, middleware.RequirePermission(h.permissions, authorization.DisputesManage), echomiddleware.BodyLimit(1<<20))
	reviews.POST("/:id/dispute", h.OpenReview, middleware.RequirePermission(h.permissions, authorization.DisputesCreateOwn), echomiddleware.BodyLimit(1<<20))
}
