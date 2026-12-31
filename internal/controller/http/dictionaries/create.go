package dictionaries

import (
	"net/http"

	domaindictionaries "skipper-backend/internal/domain/dictionaries"

	"github.com/labstack/echo/v5"
)

func (h *Handler) CreateSkill(c *echo.Context) error {
	var request CreateSkillRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}

	skill, err := h.service.CreateSkill(c.Request().Context(), domaindictionaries.CreateSkillInput{
		Name: request.Name, Synonyms: request.Synonyms,
	})
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, skillToResponse(skill))
}

func (h *Handler) CreateIndustry(c *echo.Context) error {
	var request CreateIndustryRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}

	industry, err := h.service.CreateIndustry(c.Request().Context(), domaindictionaries.CreateIndustryInput{Name: request.Name})
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, IndustryResponse{ID: industry.ID, Name: industry.Name})
}
