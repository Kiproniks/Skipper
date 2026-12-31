package chat

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func (h *Handler) RegisterRoutes(group *echo.Group) {
	group.GET("", h.List)
	group.POST("", h.Open, middleware.BodyLimit(1<<20))
	group.DELETE("/:id", h.Hide)
	group.GET("/:id/attachments/:attachment_id", h.DownloadAttachment)
	group.GET("/:id/messages", h.GetHistory)
	group.POST("/:id/messages", h.SendMessage, middleware.BodyLimit(6<<20))
	group.POST("/:id/read", h.MarkRead, middleware.BodyLimit(1<<20))
}
