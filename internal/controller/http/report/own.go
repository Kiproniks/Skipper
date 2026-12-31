package report

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Create(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	var request CreateRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}
	item, err := h.service.Create(c.Request().Context(), actor.UserID, createToInput(request))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, receiptToResponse(*item))
}

func (h *Handler) ListOwn(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	items, err := h.service.ListOwn(c.Request().Context(), actor.UserID)
	if err != nil {
		return err
	}
	response := ListResponse{
		Items: make([]SummaryResponse, 0, len(items)),
	}
	for _, item := range items {
		response.Items = append(response.Items, summaryToResponse(item))
	}
	return c.JSON(http.StatusOK, response)
}

func (h *Handler) GetOwn(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}
	item, err := h.service.GetOwn(c.Request().Context(), actor.UserID, c.Param("id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, detailsToResponse(*item))
}
