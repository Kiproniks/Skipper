package chat

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"
	domainchat "skipper-backend/internal/domain/chat"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Open(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	var request OpenChatRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}

	chatID, created, err := h.service.Open(c.Request().Context(), domainchat.OpenChatInput{
		UserID:      actor.UserID,
		RecipientID: request.RecipientID,
	})
	if err != nil {
		return err
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}

	return c.JSON(status, OpenChatResponse{ID: chatID})
}
