package dictionaries

import (
	"net/http"

	domaindictionaries "skipper-backend/internal/domain/dictionaries"

	"github.com/labstack/echo/v5"
)

func (h *Handler) PatchSkill(c *echo.Context) error {
	var request PatchSkillRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}

	skill, err := h.service.PatchSkill(c.Request().Context(), domaindictionaries.PatchSkillInput{
		ID: c.Param("id"), Name: request.Name,
		Synonyms: request.Synonyms,
	})
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, skillToResponse(skill))
}
