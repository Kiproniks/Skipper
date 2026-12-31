package dictionaries

import "strings"

func normalizeCreateSkillInput(input *CreateSkillInput) {
	input.Name = strings.TrimSpace(input.Name)
	for i := range input.Synonyms {
		input.Synonyms[i] = strings.TrimSpace(input.Synonyms[i])
	}
}

func normalizePatchSkillInput(input *PatchSkillInput) {
	input.Name = trimDictionaryString(input.Name)
	for i := range input.Synonyms {
		input.Synonyms[i] = strings.TrimSpace(input.Synonyms[i])
	}
}

func trimDictionaryString(value *string) *string {
	if value == nil {
		return nil
	}

	trimmed := strings.TrimSpace(*value)

	return &trimmed
}
