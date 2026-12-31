package review

import (
	"errors"
	"mime"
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
	mediaType, _, err := mime.ParseMediaType(c.Request().Header.Get(echo.HeaderContentType))
	if err != nil || mediaType != echo.MIMEApplicationJSON {
		return echo.NewHTTPError(http.StatusUnsupportedMediaType, "application/json is required")
	}
	request, err := decodeCreateRequest(c.Request().Body)
	if err != nil {
		var httpError echo.HTTPStatusCoder
		if errors.As(err, &httpError) {
			return err
		}
		return echo.NewHTTPError(http.StatusBadRequest, "invalid JSON request")
	}
	item, err := h.service.Create(c.Request().Context(), createToInput(actor.UserID, request))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, reviewToResponse(item))
}
