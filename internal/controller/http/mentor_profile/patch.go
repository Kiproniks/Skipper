package profile

import (
	"encoding/json"
	"net/http"

	"skipper-backend/internal/controller/http/middleware"
	"skipper-backend/internal/domain"

	"github.com/labstack/echo/v5"
)

func (h *Handler) PatchProfile(c *echo.Context) error {
	actor, ok := middleware.GetAuthUser(c)
	if !ok {
		return domain.ErrUnauthorized
	}

	var request PatchProfileRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}

	input := patchProfileToInput(actor.UserID, request)
	if input.MentorProfile != nil && input.MentorProfile.WorkExperienceProvided {
		err = json.Unmarshal(request.MentorProfile.WorkExperience, &input.MentorProfile.WorkExperience)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid work experience").Wrap(err)
		}
	}
	profile, err := h.service.PatchProfile(c.Request().Context(), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, profileToResponse(profile))
}
