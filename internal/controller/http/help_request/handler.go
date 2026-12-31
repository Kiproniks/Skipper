package helprequest

import (
	"skipper-backend/internal/domain/authorization"
	"skipper-backend/internal/domain/help_request"
)

type Handler struct {
	service     *helprequest.Service
	permissions *authorization.Permissions
}

func NewHandler(service *helprequest.Service, permissions *authorization.Permissions) *Handler {
	return &Handler{
		service:     service,
		permissions: permissions,
	}
}
