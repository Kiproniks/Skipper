package websocket

import (
	"skipper-backend/config"
	domainauth "skipper-backend/internal/domain/auth"
	domainchat "skipper-backend/internal/domain/chat"
	"skipper-backend/internal/domain/notification"
)

type Handler struct {
	service        *domainauth.Service
	chats          *domainchat.Service
	notifications  *notification.Service
	connections    *Registry
	allowedOrigins map[string]struct{}
}

func NewHandler(service *domainauth.Service, chats *domainchat.Service, notifications *notification.Service, connections *Registry, cfg config.HTTPConfig) *Handler {
	origins := make(map[string]struct{}, len(cfg.WebSocketAllowedOrigins))
	for _, origin := range cfg.WebSocketAllowedOrigins {
		origins[origin] = struct{}{}
	}
	return &Handler{
		service:        service,
		chats:          chats,
		notifications:  notifications,
		connections:    connections,
		allowedOrigins: origins,
	}
}
