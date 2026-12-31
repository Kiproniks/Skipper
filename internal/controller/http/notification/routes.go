package notification

import (
	domainnotification "skipper-backend/internal/domain/notification"

	"github.com/labstack/echo/v5"
	echomiddleware "github.com/labstack/echo/v5/middleware"
)

type Handler struct {
	service *domainnotification.Service
}

func NewHandler(service *domainnotification.Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) RegisterRoutes(group *echo.Group) {
	group.GET("", h.List)
	group.PATCH("/:id", h.SetRead, echomiddleware.BodyLimit(1<<20))
	group.DELETE("/:id", h.Delete)
}
