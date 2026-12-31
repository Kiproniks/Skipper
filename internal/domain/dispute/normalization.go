package dispute

import "strings"

func normalizeOpen(input OpenInput) OpenInput {
	input.Reason = strings.TrimSpace(input.Reason)
	if input.Comment != nil {
		value := strings.TrimSpace(*input.Comment)
		input.Comment = &value
	}
	return input
}

func normalizeUpdate(input UpdateInput) UpdateInput {
	if input.Comment != nil {
		value := strings.TrimSpace(*input.Comment)
		input.Comment = &value
	}
	return input
}
