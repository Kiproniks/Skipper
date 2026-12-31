package postgres

import (
	"skipper-backend/internal/domain"
	"time"
)

type mentorApplicationRow struct {
	ID               uint
	UserID           uint
	DateOfBirth      *time.Time
	IndustryID       uint
	IndustryName     string
	Skills           []mentorApplicationSkillRow
	WorkExperience   []domain.MentorApplicationExperience
	Status           domain.MentorApplicationStatus
	ApplicantComment *string
	Comment          *string
	ReviewerID       *uint
	CreatedAt        time.Time
	ReviewedAt       *time.Time
	Attachments      []fileAttachmentRow
}

type fileAttachmentRow struct {
	ID          uint
	Filename    string
	ContentType string
	SizeBytes   int64
}

type mentorApplicationSkillRow struct {
	ID       uint
	Name     string
	Synonyms []string
	Action   domain.MentorApplicationSkillAction
}

type lockedMentorApplicationRow struct {
	UserID      uint
	IndustryID  int64
	Status      domain.MentorApplicationStatus
	DateOfBirth *time.Time
	IsRepeat    bool
}

type mentorApplicationCardRow struct {
	ID             uint
	AuthorID       uint
	AuthorName     string
	AuthorLastName string
	AvatarKey      *string
	IndustryID     uint
	IndustryName   string
	Skills         []mentorApplicationSkillRow
	Status         domain.MentorApplicationStatus
	ReviewerID     *uint
	CreatedAt      time.Time
	ReviewedAt     *time.Time
}
