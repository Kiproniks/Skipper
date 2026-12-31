package mentorapplication

import (
	"time"

	"skipper-backend/internal/controller/http/dictionaries"
	"skipper-backend/internal/domain"
)

type ApplicationsResponse struct {
	Items []ApplicationResponse `json:"items"`
}

type AdminApplicationCardsResponse struct {
	Items []AdminApplicationCardResponse `json:"items"`
}

type AdminApplicationCardResponse struct {
	ID         uint                           `json:"id"`
	Author     ApplicationAuthorResponse      `json:"author"`
	Industry   dictionaries.IndustryResponse  `json:"industry"`
	Skills     []ApplicationSkillResponse     `json:"skills"`
	Status     domain.MentorApplicationStatus `json:"status"`
	ReviewerID *uint                          `json:"reviewer_id"`
	CreatedAt  time.Time                      `json:"created_at"`
	ReviewedAt *time.Time                     `json:"reviewed_at"`
}

type ApplicationAuthorResponse struct {
	ID        uint    `json:"id"`
	Name      string  `json:"name"`
	LastName  string  `json:"last_name"`
	AvatarURL *string `json:"avatar_url"`
}

type ApplicationResponse struct {
	ID               uint                                 `json:"id"`
	UserID           uint                                 `json:"user_id"`
	DateOfBirth      *string                              `json:"date_of_birth"`
	Industry         dictionaries.IndustryResponse        `json:"industry"`
	Skills           []ApplicationSkillResponse           `json:"skills"`
	WorkExperience   []domain.MentorApplicationExperience `json:"work_experience"`
	Attachments      []AttachmentResponse                 `json:"attachments"`
	Status           domain.MentorApplicationStatus       `json:"status"`
	Comment          *string                              `json:"comment"`
	ApplicantComment *string                              `json:"applicant_comment"`
	ReviewerID       *uint                                `json:"reviewer_id"`
	CreatedAt        time.Time                            `json:"created_at"`
	ReviewedAt       *time.Time                           `json:"reviewed_at"`
}

type AttachmentResponse struct {
	ID          uint   `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	SizeBytes   int64  `json:"size_bytes"`
}

type ApplicationSkillResponse struct {
	ID       uint                                `json:"id"`
	Name     string                              `json:"name"`
	Synonyms []string                            `json:"synonyms"`
	Action   domain.MentorApplicationSkillAction `json:"action"`
}
