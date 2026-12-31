package consultationoffer

import domainoffer "skipper-backend/internal/domain/consultation_offer"

type Handler struct{ service *domainoffer.Service }

func NewHandler(service *domainoffer.Service) *Handler { return &Handler{service: service} }
