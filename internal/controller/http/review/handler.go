package review

import (
	"skipper-backend/internal/domain/authorization"
	domainreview "skipper-backend/internal/domain/review"
)

type Handler struct {
	service     *domainreview.Service
	permissions *authorization.Permissions
}

func NewHandler(service *domainreview.Service, permissions *authorization.Permissions) *Handler {
	return &Handler{
		service:     service,
		permissions: permissions,
	}
}
