package dictionaries

import (
	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain/authorization"

	"github.com/labstack/echo/v5"
)

func (h *Handler) RegisterRoutes(public, authenticated *echo.Group, permissions *authorization.Permissions) {
	public.GET("/skills", h.ListSkills)
	public.GET("/industries", h.ListIndustries)
	public.GET("/industries-with-skills", h.ListIndustriesWithSkills)
	write := middleware.RequirePermission(permissions, authorization.DictionariesWrite)
	authenticated.POST("/skills", h.CreateSkill, write)
	authenticated.PATCH("/skills/:id", h.PatchSkill, write)
	authenticated.POST("/industries", h.CreateIndustry, write)
}
