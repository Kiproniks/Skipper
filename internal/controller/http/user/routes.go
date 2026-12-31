package user

import (
	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain/authorization"

	"github.com/labstack/echo/v5"
)

func (h *Handler) RegisterRoutes(group *echo.Group, permissions *authorization.Permissions) {
	group.GET("/me", h.GetUserInfo, middleware.RequirePermission(permissions, authorization.AccountReadOwn))
	group.PATCH("/me", h.PatchUserInfo, middleware.RequirePermission(permissions, authorization.AccountUpdateOwn))
	group.DELETE("/me", h.DeleteUser, middleware.RequirePermission(permissions, authorization.AccountDeleteOwn))
	manageAvatar := middleware.RequirePermission(permissions, authorization.AccountAvatarManageOwn)
	group.POST("/avatar", h.SetAvatar, manageAvatar)
	group.DELETE("/avatar", h.DeleteAvatar, manageAvatar)
}

func (h *Handler) RegisterAdminRoutes(group *echo.Group, permissions *authorization.Permissions) {
	group.POST("/:id/grant-admin", h.GrantAdminRole, middleware.RequirePermission(permissions, authorization.UsersGrantAdmin))
}
