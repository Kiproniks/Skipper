package report

import (
	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain/authorization"
	domainreport "skipper-backend/internal/domain/report"

	"github.com/labstack/echo/v5"
	echomiddleware "github.com/labstack/echo/v5/middleware"
)

type Handler struct {
	service *domainreport.Service
}

func NewHandler(service *domainreport.Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) RegisterRoutes(own, admin *echo.Group, permissions *authorization.Permissions) {
	readOwn := middleware.RequirePermission(permissions, authorization.ReportsReadOwn)
	readAny := middleware.RequirePermission(permissions, authorization.ReportsReadAny)
	own.GET("", h.ListOwn, readOwn)
	own.GET("/:id", h.GetOwn, readOwn)
	own.POST("", h.Create, middleware.RequirePermission(permissions, authorization.ReportsCreate), echomiddleware.BodyLimit(1<<20))
	admin.GET("", h.ListAdmin, readAny)
	admin.GET("/:id", h.GetAdmin, readAny)
	admin.PATCH("/:id", h.Update, middleware.RequirePermission(permissions, authorization.ReportsManage), echomiddleware.BodyLimit(1<<20))
}
