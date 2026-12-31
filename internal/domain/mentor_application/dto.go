package mentorapplication

import (
	"time"

	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/files"
)

type CreateInput struct {
	IndustryID       int64                                `validate:"gt=0"`
	SkillIDs         []int64                              `validate:"max=30"`
	WorkExperience   []domain.MentorApplicationExperience `validate:"max=20"`
	ApplicantComment string                               `validate:"required,max=3000"`
	DateOfBirth      string                               `validate:"required"`
	Files            []files.Input                        `validate:"max=5"`
}

type PatchInput struct {
	IndustryID          *int64                               `validate:"omitempty,gt=0"`
	SkillIDs            []int64                              `validate:"max=30"`
	WorkExperience      []domain.MentorApplicationExperience `validate:"omitempty,max=20"`
	ApplicantComment    *string                              `validate:"omitnil,min=1,max=3000"`
	DateOfBirth         *string
	Files               []files.Input `validate:"max=5"`
	RemoveAttachmentIDs []int64       `validate:"omitnil,min=1,max=5,unique,dive,gt=0"`
}

type RejectInput struct {
	Comment *string `validate:"required,min=1,max=3000"`
}

type AdminApplicationCardOutput struct {
	ID         uint
	Author     ApplicationAuthorOutput
	Industry   domain.DictionaryItem
	Skills     []domain.MentorApplicationSkill
	Status     domain.MentorApplicationStatus
	ReviewerID *uint
	CreatedAt  time.Time
	ReviewedAt *time.Time
}

type ApplicationAuthorOutput struct {
	ID        uint
	Name      string
	LastName  string
	AvatarURL *string
}
