package dictionaries

import (
	"context"
	"fmt"
)

func (s *Service) PatchSkill(ctx context.Context, input PatchSkillInput) (*SkillOutput, error) {
	id, err := parseSkillID(input.ID)
	if err != nil {
		return nil, err
	}

	normalizePatchSkillInput(&input)

	err = validateDictionaryInput(&input)
	if err != nil {
		return nil, err
	}

	skill, err := s.dictionaries.UpdateSkill(ctx, id, patchSkillToDomain(&input))
	if err != nil {
		return nil, fmt.Errorf("update dictionary skill: %w", err)
	}
	if skill == nil {
		return nil, fmt.Errorf("update dictionary skill returned no data")
	}

	return skillToOutput(skill), nil
}
