package mentorapplication

import "skipper-backend/internal/domain"

func normalizeCreateInput(input *CreateInput) {
	if input.WorkExperience == nil {
		input.WorkExperience = []domain.MentorApplicationExperience{}
	}
	domain.NormalizeMentorWorkExperience(input.WorkExperience)
}
