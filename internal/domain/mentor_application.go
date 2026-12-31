package domain

import "time"

type MentorApplicationStatus string

const (
	MentorApplicationNew      MentorApplicationStatus = "new"
	MentorApplicationPending  MentorApplicationStatus = "pending"
	MentorApplicationApproved MentorApplicationStatus = "approved"
	MentorApplicationRejected MentorApplicationStatus = "rejected"
)

const MaxMentorSkills = 30

type MentorApplicationSkillAction string

const (
	MentorApplicationSkillAdd    MentorApplicationSkillAction = "add"
	MentorApplicationSkillRemove MentorApplicationSkillAction = "remove"
)

type MentorApplicationSkill struct {
	Skill
	Action MentorApplicationSkillAction
}

type MentorApplication struct {
	ID               uint
	UserID           uint
	DateOfBirth      *time.Time
	Industry         DictionaryItem
	Skills           []MentorApplicationSkill
	WorkExperience   []MentorApplicationExperience
	Status           MentorApplicationStatus
	ApplicantComment *string
	Comment          *string
	ReviewerID       *uint
	CreatedAt        time.Time
	ReviewedAt       *time.Time
	Attachments      []FileAttachment
}

type FileAttachment struct {
	ID          uint
	Filename    string
	ContentType string
	SizeBytes   int64
}

// MentorApplicationExperience preserves the submitted month values in the application snapshot.
type MentorApplicationExperience struct {
	CompanyName string  `json:"company_name"`
	Position    string  `json:"position"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date"`
	Description *string `json:"description"`
}
