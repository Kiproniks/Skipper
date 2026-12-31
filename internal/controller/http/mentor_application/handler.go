package mentorapplication

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/authorization"
	domainapplication "skipper-backend/internal/domain/mentor_application"

	"github.com/labstack/echo/v5"
)

type Handler struct {
	service     *domainapplication.Service
	permissions *authorization.Permissions
}

func NewHandler(service *domainapplication.Service, permissions *authorization.Permissions) *Handler {
	return &Handler{service: service, permissions: permissions}
}

func (h *Handler) List(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	applications, err := h.service.List(c.Request().Context(), actor.UserID)
	if err != nil {
		return err
	}

	items := make([]ApplicationResponse, len(applications))
	for i := range applications {
		items[i] = applicationToResponse(&applications[i])
	}

	return c.JSON(http.StatusOK, ApplicationsResponse{Items: items})
}

func (h *Handler) ListAdminCards(c *echo.Context) error {
	cards, err := h.service.ListAdminCards(c.Request().Context())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, adminApplicationCardsToResponse(cards))
}

func (h *Handler) Get(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	canReadAny := h.permissions.Allows(actor.Role, authorization.MentorApplicationsReadAny)
	application, err := h.service.Get(c.Request().Context(), actor.UserID, canReadAny, c.Param("id"))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, applicationToResponse(application))
}
