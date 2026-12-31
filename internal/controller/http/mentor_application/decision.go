package mentorapplication

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"
	domainapplication "skipper-backend/internal/domain/mentor_application"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Approve(c *echo.Context) error {
	_, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	application, err := h.service.Approve(c.Request().Context(), c.Param("id"))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, applicationToResponse(application))
}

func (h *Handler) Reject(c *echo.Context) error {
	_, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	var request RejectApplicationRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}

	application, err := h.service.Reject(c.Request().Context(), c.Param("id"), domainapplication.RejectInput{
		Comment: request.Comment,
	})
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, applicationToResponse(application))
}
