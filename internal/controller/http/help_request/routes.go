package helprequest

import (
	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain/authorization"

	"github.com/labstack/echo/v5"
)

func (h *Handler) RegisterRoutes(group *echo.Group) {
	read := middleware.RequireAnyPermission(h.permissions, authorization.HelpRequestsReadOwn, authorization.HelpRequestsReadOpen)
	group.GET("", h.List, read)
	group.GET("/:id", h.Get, read)
	group.POST("", h.Create, middleware.RequirePermission(h.permissions, authorization.HelpRequestsCreate))
	group.PATCH("/:id", h.Patch, middleware.RequirePermission(h.permissions, authorization.HelpRequestsUpdateOwn))
	group.DELETE("/:id", h.Delete, middleware.RequirePermission(h.permissions, authorization.HelpRequestsDeleteOwn))
}
