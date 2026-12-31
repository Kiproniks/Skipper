package chat

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"
	domainchat "skipper-backend/internal/domain/chat"

	"github.com/labstack/echo/v5"
)

type Handler struct {
	service *domainchat.Service
}

func NewHandler(service *domainchat.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	output, err := h.service.List(c.Request().Context(), actor.UserID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, chatsToResponse(output))
}

func (h *Handler) GetHistory(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	output, err := h.service.GetHistory(c.Request().Context(), c.Param("id"), actor.UserID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, chatHistoryToResponse(output))
}
