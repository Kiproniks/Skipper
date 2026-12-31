package mentorservice

import "strings"

func normalizeCreateServiceInput(input *CreateServiceInput) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	input.Currency = strings.TrimSpace(input.Currency)
}

func normalizePatchServiceInput(input *PatchServiceInput) {
	input.Title = trimServiceString(input.Title)
	input.Description = trimServiceString(input.Description)
	input.Currency = trimServiceString(input.Currency)
}

func trimServiceString(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return &trimmed
}
