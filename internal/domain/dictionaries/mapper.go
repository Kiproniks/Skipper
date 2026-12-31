package dictionaries

import "skipper-backend/internal/domain"

func skillToOutput(skill *domain.Skill) *SkillOutput {
	synonyms := skill.Synonyms

	if synonyms == nil {
		synonyms = []string{}
	}

	return &SkillOutput{
		ID:       skill.ID,
		Name:     skill.Name,
		Synonyms: synonyms}
}

func createSkillToDomain(input *CreateSkillInput) domain.Skill {
	return domain.Skill{
		Name:     input.Name,
		Synonyms: input.Synonyms}
}

func patchSkillToDomain(input *PatchSkillInput) domain.SkillChanges {
	return domain.SkillChanges{
		Name:     input.Name,
		Synonyms: input.Synonyms,
	}
}
