package profile

import (
	"time"

	"skipper-backend/internal/domain"
)

type ProfileOutput struct {
	ID            uint
	Name          string
	LastName      string
	AvatarURL     *string
	IsOnline      bool
	LastSeenAt    *time.Time
	MentorProfile *MentorProfileOutput
}

type MentorProfileOutput struct {
	Headline            string
	About               string
	Contacts            []domain.ProfileContact
	AcceptingNewClients bool
	Skills              []SkillOutput
	HelpTopics          []string
	Industries          []DictionaryItemOutput
	WorkExperience      []WorkExperienceOutput
	Stats               *MentorStatsOutput
	Reviews             []ReviewOutput
	Services            []MentorServiceOutput
}

type ReviewOutput struct {
	ID        uint
	MentorID  uint
	Author    ReviewAuthorOutput
	Rating    int32
	Text      *string
	CreatedAt time.Time
}

type ReviewAuthorOutput struct {
	ID        uint
	Name      string
	LastName  string
	AvatarURL *string
}

type DictionaryItemOutput struct {
	ID   uint
	Name string
}

type SkillOutput struct {
	ID       uint
	Name     string
	Synonyms []string
}

type WorkExperienceOutput struct {
	CompanyName string
	Position    string
	StartDate   string
	EndDate     *string
	Description *string
}

type MentorStatsOutput struct {
	CompletedSessionsCount uint
	ReviewsCount           uint
	RatingAverage          *float64
}

type MentorServiceOutput struct {
	ID                     int32
	Title                  string
	Description            string
	SessionsCount          int32
	SessionDurationMinutes int32
	PriceAmount            int64
	Currency               string
	IsActive               bool
}

type PatchProfileInput struct {
	UserID        uint                     `validate:"required"`
	MentorProfile *PatchMentorProfileInput `validate:"required"`
}

type PatchMentorProfileInput struct {
	Headline               *string `validate:"omitnil,min=1,max=150"`
	About                  *string `validate:"omitnil,min=1,max=5500"`
	Contacts               []map[string]string
	AcceptingNewClients    *bool
	HelpTopics             []string                             `validate:"omitnil,max=20,unique,dive,max=30"`
	SkillIDsProvided       bool                                 `validate:"eq=false"`
	IndustryIDsProvided    bool                                 `validate:"eq=false"`
	WorkExperience         []domain.MentorApplicationExperience `validate:"max=20"`
	WorkExperienceProvided bool
}
