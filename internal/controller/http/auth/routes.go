package auth

import (
	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain/authorization"

	"github.com/labstack/echo/v5"
)

func (h *Handler) RegisterRoutes(
	public *echo.Group,
	authenticated *echo.Group,
	permissions *authorization.Permissions,
	loginRateLimiter echo.MiddlewareFunc,
	registerRateLimiter echo.MiddlewareFunc,
) {
	public.POST("/register", h.Register, registerRateLimiter)
	public.POST("/login", h.Login, loginRateLimiter)
	public.POST("/refresh", h.Refresh)
	public.POST("/logout", h.Logout)
	authenticated.POST("/ws-ticket", h.CreateWebSocketTicket)
	authenticated.POST("/change-password", h.ChangePassword)
	manageSessions := middleware.RequirePermission(permissions, authorization.AuthSessionsManageOwn)
	authenticated.POST("/logout-all", h.LogoutAll, manageSessions)
	authenticated.GET("/sessions", h.ListSessions, manageSessions)
	authenticated.DELETE("/sessions/:id", h.DeleteSession, manageSessions)
}
