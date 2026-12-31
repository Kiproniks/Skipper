package review

import (
	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain/authorization"

	"github.com/labstack/echo/v5"
	echomiddleware "github.com/labstack/echo/v5/middleware"
)

func (h *Handler) RegisterRoutes(group *echo.Group, permissions *authorization.Permissions) {
	group.GET("/:id", h.Get)
	group.PATCH("/:id", h.Update, echomiddleware.BodyLimit(1<<20))
	group.POST("", h.Create, middleware.RequirePermission(permissions, authorization.ReviewsCreate), echomiddleware.BodyLimit(1<<20))
}
