package mentorapplication

import (
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/files"
	domainapplication "skipper-backend/internal/domain/mentor_application"

	"github.com/labstack/echo/v5"
)

func (h *Handler) Patch(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	var request PatchApplicationRequest
	var inputs []files.Input
	mediaType, err := applicationMediaType(c)
	if err != nil {
		return err
	}
	if mediaType == "multipart/form-data" {
		var cleanup func()
		_, inputs, cleanup, err = applicationMultipart(c, false)
		defer cleanup()
	} else {
		err = bindApplicationJSON(c, &request)
	}
	if err != nil {
		return err
	}

	application, err := h.service.Patch(c.Request().Context(), actor.UserID, c.Param("id"), domainapplication.PatchInput{
		IndustryID:          request.IndustryID,
		SkillIDs:            request.SkillIDs,
		WorkExperience:      request.WorkExperience,
		ApplicantComment:    request.ApplicantComment,
		DateOfBirth:         request.DateOfBirth,
		Files:               inputs,
		RemoveAttachmentIDs: request.RemoveAttachmentIDs,
	})
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, applicationToResponse(application))
}
