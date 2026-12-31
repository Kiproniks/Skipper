package dispute

import (
	"skipper-backend/internal/domain/authorization"
	"skipper-backend/internal/domain/dispute"
)

type Handler struct {
	service     *dispute.Service
	permissions *authorization.Permissions
}

func NewHandler(service *dispute.Service, permissions *authorization.Permissions) *Handler {
	return &Handler{
		service:     service,
		permissions: permissions,
	}
}
