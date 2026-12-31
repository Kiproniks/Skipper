package consultation

import "skipper-backend/internal/domain/consultation"

type Handler struct {
	service *consultation.Service
}

func NewHandler(service *consultation.Service) *Handler {
	return &Handler{service: service}
}
