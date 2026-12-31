package report

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) ListAdmin(c *echo.Context) error {
	var request AdminListRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}
	items, err := h.service.ListAdmin(c.Request().Context(), adminListToFilter(request))
	if err != nil {
		return err
	}
	response := AdminListResponse{
		Items: make([]AdminSummaryResponse, 0, len(items)),
	}
	for _, item := range items {
		response.Items = append(response.Items, adminSummaryToResponse(item))
	}
	return c.JSON(http.StatusOK, response)
}

func (h *Handler) GetAdmin(c *echo.Context) error {
	item, err := h.service.GetAdmin(c.Request().Context(), c.Param("id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, adminDetailsToResponse(*item))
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
	item, err := h.service.Update(c.Request().Context(), actor.UserID, c.Param("id"), updateToInput(request))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, adminDetailsToResponse(*item))
}
