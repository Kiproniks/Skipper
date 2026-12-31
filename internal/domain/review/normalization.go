package review

import "strings"

func normalizeCreateInput(input *CreateInput) {
	input.Text = normalizeText(input.Text)
}

func normalizeText(value *string) *string {
	if value == nil {
		return nil
	}
	text := strings.TrimSpace(*value)
	if text == "" {
		return nil
	}
	return &text
}
