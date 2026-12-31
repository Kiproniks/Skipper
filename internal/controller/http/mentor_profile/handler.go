package profile

import domainprofile "skipper-backend/internal/domain/mentor_profile"

type Handler struct {
	service *domainprofile.Service
}

func NewHandler(service *domainprofile.Service) *Handler {
	return &Handler{service: service}
}
