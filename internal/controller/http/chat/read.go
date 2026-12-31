package chat

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) MarkRead(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	var input MarkReadInput
	err := c.Bind(&input)
	if err != nil {
		return err
	}
	input.UserID = actor.UserID
	input.ChatID = c.Param("id")

	state, _, err := h.service.MarkRead(c.Request().Context(), markReadToInput(input))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, markReadToResponse(state))
}
