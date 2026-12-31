package profile

import (
	"strings"

	"skipper-backend/internal/domain"
)

func normalizePatchProfileInput(input *PatchProfileInput) {
	if input == nil || input.MentorProfile == nil {
		return
	}

	input.MentorProfile.Headline = trimProfileString(input.MentorProfile.Headline)
	input.MentorProfile.About = trimProfileString(input.MentorProfile.About)
	domain.NormalizeMentorWorkExperience(input.MentorProfile.WorkExperience)
}

func trimProfileString(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return &trimmed
}
