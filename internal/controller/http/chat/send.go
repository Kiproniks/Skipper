package chat

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) SendMessage(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	var input SendMessageInput
	cleanup, err := bindMessage(c, &input)
	defer cleanup()
	if err != nil {
		return err
	}
	input.UserID = actor.UserID
	input.ChatID = c.Param("id")

	message, created, err := h.service.SendMessage(c.Request().Context(), sendMessageToInput(input))
	if err != nil {
		return err
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	return c.JSON(status, chatMessageToResponse(*message))
}
