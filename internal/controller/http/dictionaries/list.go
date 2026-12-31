package dictionaries

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

func (h *Handler) ListSkills(c *echo.Context) error {
	skills, err := h.service.ListSkills(c.Request().Context())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, skillsToResponse(skills))
}

func (h *Handler) ListIndustries(c *echo.Context) error {
	industries, err := h.service.ListIndustries(c.Request().Context())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, industriesToResponse(industries))
}

func (h *Handler) ListIndustriesWithSkills(c *echo.Context) error {
	groups, err := h.service.ListIndustriesWithSkills(c.Request().Context())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, industriesWithSkillsToResponse(groups))
}
