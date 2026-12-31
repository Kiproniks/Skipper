package mentorapplication

import (
	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain/authorization"

	"github.com/labstack/echo/v5"
)

func (h *Handler) RegisterRoutes(group *echo.Group) {
	group.GET("", h.List, middleware.RequirePermission(h.permissions, authorization.MentorApplicationsReadOwn))
	group.POST("", h.Create, middleware.RequirePermission(h.permissions, authorization.MentorApplicationsCreate))
	group.GET("/:id", h.Get, middleware.RequireAnyPermission(h.permissions,
		authorization.MentorApplicationsReadOwn, authorization.MentorApplicationsReadAny))
	group.PATCH("/:id", h.Patch, middleware.RequirePermission(h.permissions, authorization.MentorApplicationsUpdateOwn))
	group.DELETE("/:id", h.Delete, middleware.RequirePermission(h.permissions, authorization.MentorApplicationsDeleteOwn))
}

func (h *Handler) RegisterAdminRoutes(group *echo.Group) {
	group.GET("", h.ListAdminCards, middleware.RequirePermission(h.permissions, authorization.MentorApplicationsReadAny))
	group.POST("/:id/start-review", h.StartReview, middleware.RequirePermission(h.permissions, authorization.MentorApplicationsStartReview))
	group.POST("/:id/approve", h.Approve, middleware.RequirePermission(h.permissions, authorization.MentorApplicationsApprove))
	group.POST("/:id/reject", h.Reject, middleware.RequirePermission(h.permissions, authorization.MentorApplicationsReject))
}
