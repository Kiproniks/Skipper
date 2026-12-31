package mentorservice

import domainservice "skipper-backend/internal/domain/mentor_service"

type Handler struct {
	service *domainservice.Service
}

func NewHandler(service *domainservice.Service) *Handler {
	return &Handler{service: service}
}
