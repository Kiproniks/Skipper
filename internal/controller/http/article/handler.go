package article

import (
	"skipper-backend/internal/domain/article"
	"skipper-backend/internal/domain/authorization"
)

type Handler struct {
	service     *article.Service
	permissions *authorization.Permissions
}

func NewHandler(service *article.Service, permissions *authorization.Permissions) *Handler {
	return &Handler{service: service, permissions: permissions}
}
