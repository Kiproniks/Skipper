package files

import (
	"skipper-backend/internal/domain/authorization"
	domainfiles "skipper-backend/internal/domain/files"
)

type Handler struct {
	service     *domainfiles.Service
	permissions *authorization.Permissions
}

func NewHandler(service *domainfiles.Service, permissions *authorization.Permissions) *Handler {
	return &Handler{service: service, permissions: permissions}
}
