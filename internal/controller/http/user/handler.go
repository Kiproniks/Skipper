package user

import (
	"skipper-backend/config"
	domainuser "skipper-backend/internal/domain/user"
)

type Handler struct {
	service      *domainuser.Service
	cookieSecure bool
}

func NewHandler(service *domainuser.Service, cfg config.HTTPConfig) *Handler {
	return &Handler{service: service, cookieSecure: cfg.CookieSecure}
}
