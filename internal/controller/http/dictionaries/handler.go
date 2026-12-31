package dictionaries

import domaindictionaries "skipper-backend/internal/domain/dictionaries"

type Handler struct {
	service *domaindictionaries.Service
}

func NewHandler(service *domaindictionaries.Service) *Handler {
	return &Handler{service: service}
}
