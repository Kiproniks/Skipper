package article

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain/authorization"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Get(c *echo.Context) error {
	actor, authenticated := middleware.GetAuthUser(c)
	canModerate := authenticated && h.permissions.Allows(actor.Role, authorization.ArticlesModerate)
	item, err := h.service.Get(c.Request().Context(), actor.UserID, canModerate, c.Param("id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, articleToResponse(item))
}
