package dispute

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"
	domaindispute "skipper-backend/internal/domain/dispute"

	"github.com/labstack/echo/v5"
)

func (h *Handler) OpenReview(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	var request OpenRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}
	input, err := openToInput(request)
	if err != nil {
		return err
	}
	item, err := h.service.OpenReview(c.Request().Context(), actor.UserID, c.Param("id"), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, disputeToResponse(*item, actor.UserID))
}

func (h *Handler) Update(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	var request UpdateRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}
	item, err := h.service.Update(c.Request().Context(), actor.UserID, c.Param("id"), domaindispute.UpdateInput{
		Action:   request.Action,
		Decision: request.Decision,
		Comment:  request.Comment,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, disputeToResponse(*item, actor.UserID))
}
