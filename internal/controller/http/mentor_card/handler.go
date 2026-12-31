package mentorcard

import (
	"net/http"
	domainmentorcard "skipper-backend/internal/domain/mentor_card"

	"github.com/labstack/echo/v5"
)

type Handler struct {
	service *domainmentorcard.Service
}

func NewHandler(service *domainmentorcard.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *echo.Context) error {
	mentorCards, err := h.service.List(c.Request().Context())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, mentorCardsToResponse(mentorCards))
}
