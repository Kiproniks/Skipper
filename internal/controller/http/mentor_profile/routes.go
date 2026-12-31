package profile

import (
	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain/authorization"

	"github.com/labstack/echo/v5"
)

func (h *Handler) RegisterRoutes(public, authenticated *echo.Group, permissions *authorization.Permissions) {
	public.GET("/:id", h.GetProfile)
	authenticated.PATCH("/me", h.PatchProfile, middleware.RequirePermission(permissions, authorization.MentorProfileUpdateOwn))
}
