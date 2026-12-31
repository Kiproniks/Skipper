package article

import (
	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain/authorization"

	"github.com/labstack/echo/v5"
	echomiddleware "github.com/labstack/echo/v5/middleware"
)

func (h *Handler) RegisterRoutes(public, authenticated *echo.Group) {
	public.GET("", h.List)
	public.GET("/:id", h.Get)
	authenticated.POST("", h.Create, middleware.RequirePermission(h.permissions, authorization.ArticlesCreate), echomiddleware.BodyLimit(1<<20))
	authenticated.PATCH("/:id", h.Patch, middleware.RequirePermission(h.permissions, authorization.ArticlesUpdateOwn), echomiddleware.BodyLimit(1<<20))
	authenticated.DELETE("/:id", h.Delete, middleware.RequirePermission(h.permissions, authorization.ArticlesDeleteOwn))
}
