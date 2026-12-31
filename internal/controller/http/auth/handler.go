package auth

import (
	"skipper-backend/config"
	domainauth "skipper-backend/internal/domain/auth"
)

type Handler struct {
	service      *domainauth.Service
	cookieSecure bool
}

func NewHandler(service *domainauth.Service, cfg config.HTTPConfig) *Handler {
	return &Handler{service: service, cookieSecure: cfg.CookieSecure}
}
