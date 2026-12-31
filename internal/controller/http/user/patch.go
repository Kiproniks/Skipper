package user

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"
	domainuser "skipper-backend/internal/domain/user"

	"github.com/labstack/echo/v5"
)

func (h *Handler) PatchUserInfo(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	var request PatchUserRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}

	user, err := h.service.PatchUserInfo(c.Request().Context(), domainuser.PatchUserInput{
		ID:          actor.UserID,
		Name:        request.Name,
		LastName:    request.LastName,
		PhoneNumber: request.PhoneNumber,
	})
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, userToResponse(user))
}
