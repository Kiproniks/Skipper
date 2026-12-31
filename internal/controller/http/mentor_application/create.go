package mentorapplication

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/files"
	domainapplication "skipper-backend/internal/domain/mentor_application"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Create(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	var request CreateApplicationRequest
	var inputs []files.Input
	mediaType, err := applicationMediaType(c)
	if err != nil {
		return err
	}
	if mediaType == "multipart/form-data" {
		var cleanup func()
		request, inputs, cleanup, err = applicationMultipart(c, true)
		defer cleanup()
	} else {
		err = bindApplicationJSON(c, &request)
	}
	if err != nil {
		return err
	}

	application, err := h.service.Create(c.Request().Context(), actor.UserID, domainapplication.CreateInput{
		IndustryID:       request.IndustryID,
		SkillIDs:         request.SkillIDs,
		WorkExperience:   request.WorkExperience,
		ApplicantComment: request.ApplicantComment,
		DateOfBirth:      request.DateOfBirth,
		Files:            inputs,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, applicationToResponse(application))
}
