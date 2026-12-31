package dictionaries

import (
	"context"
	"fmt"
	"strings"

	"skipper-backend/internal/domain"
)

func (s *Service) CreateSkill(ctx context.Context, input CreateSkillInput) (*SkillOutput, error) {
	normalizeCreateSkillInput(&input)

	err := validateDictionaryInput(&input)
	if err != nil {
		return nil, err
	}

	skill, err := s.dictionaries.CreateSkill(ctx, createSkillToDomain(&input))
	if err != nil {
		return nil, fmt.Errorf("create dictionary skill: %w", err)
	}
	if skill == nil {
		return nil, fmt.Errorf("create dictionary skill returned no data")
	}

	return skillToOutput(skill), nil
}

func (s *Service) CreateIndustry(ctx context.Context, input CreateIndustryInput) (*IndustryOutput, error) {
	input.Name = strings.TrimSpace(input.Name)
	err := validateDictionaryInput(&input)
	if err != nil {
		return nil, err
	}

	industry, err := s.dictionaries.CreateIndustry(ctx, domain.DictionaryItem{Name: input.Name})
	if err != nil {
		return nil, fmt.Errorf("create dictionary industry: %w", err)
	}
	if industry == nil {
		return nil, fmt.Errorf("create dictionary industry returned no data")
	}

	return &IndustryOutput{ID: industry.ID, Name: industry.Name}, nil
}
