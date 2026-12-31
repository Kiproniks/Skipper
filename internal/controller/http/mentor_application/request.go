package mentorapplication

import "skipper-backend/internal/domain"

type CreateApplicationRequest struct {
	IndustryID       int64                                `json:"industry_id"`
	SkillIDs         []int64                              `json:"skill_ids"`
	WorkExperience   []domain.MentorApplicationExperience `json:"work_experience"`
	ApplicantComment string                               `json:"applicant_comment"`
	DateOfBirth      string                               `json:"date_of_birth"`
}

type PatchApplicationRequest struct {
	IndustryID          *int64                               `json:"industry_id"`
	SkillIDs            []int64                              `json:"skill_ids"`
	WorkExperience      []domain.MentorApplicationExperience `json:"work_experience"`
	ApplicantComment    *string                              `json:"applicant_comment"`
	DateOfBirth         *string                              `json:"date_of_birth"`
	RemoveAttachmentIDs []int64                              `json:"remove_attachment_ids"`
}

type RejectApplicationRequest struct {
	Comment *string `json:"comment"`
}
