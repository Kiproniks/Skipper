package profile

import "time"

type ProfileResponse struct {
	ID            uint                   `json:"id"`
	Name          string                 `json:"name"`
	LastName      string                 `json:"last_name"`
	AvatarURL     *string                `json:"avatar_url"`
	IsOnline      bool                   `json:"is_online"`
	LastSeenAt    *time.Time             `json:"last_seen_at"`
	MentorProfile *MentorProfileResponse `json:"mentor_profile"`
}

type MentorProfileResponse struct {
	Headline            string                   `json:"headline"`
	About               string                   `json:"about"`
	Contacts            []map[string]string      `json:"contacts"`
	AcceptingNewClients bool                     `json:"accepting_new_clients"`
	Skills              []SkillResponse          `json:"skills"`
	HelpTopics          []string                 `json:"help_topics"`
	Industries          []DictionaryItemResponse `json:"industries"`
	WorkExperience      []WorkExperienceResponse `json:"work_experience"`
	Stats               *MentorStatsResponse     `json:"stats"`
	Services            []MentorServiceResponse  `json:"services"`
	Reviews             []ReviewResponse         `json:"reviews"`
}

type ReviewResponse struct {
	ID        uint                 `json:"id"`
	MentorID  uint                 `json:"mentor_id"`
	Author    ReviewAuthorResponse `json:"author"`
	Rating    int32                `json:"rating"`
	Text      *string              `json:"text"`
	CreatedAt time.Time            `json:"created_at"`
}

type ReviewAuthorResponse struct {
	ID        uint    `json:"id"`
	Name      string  `json:"name"`
	LastName  string  `json:"last_name"`
	AvatarURL *string `json:"avatar_url"`
}

type SkillResponse struct {
	ID       uint     `json:"id"`
	Name     string   `json:"name"`
	Synonyms []string `json:"synonyms"`
}

type DictionaryItemResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type WorkExperienceResponse struct {
	CompanyName string  `json:"company_name"`
	Position    string  `json:"position"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date"`
	Description *string `json:"description"`
}

type MentorStatsResponse struct {
	CompletedSessionsCount uint     `json:"completed_sessions_count"`
	ReviewsCount           uint     `json:"reviews_count"`
	RatingAverage          *float64 `json:"rating_average"`
}

type MentorServiceResponse struct {
	ID                     int32  `json:"id"`
	Title                  string `json:"title"`
	Description            string `json:"description"`
	SessionsCount          int32  `json:"sessions_count"`
	SessionDurationMinutes int32  `json:"session_duration_minutes"`
	PriceAmount            int64  `json:"price_amount"`
	Currency               string `json:"currency"`
	IsActive               bool   `json:"is_active"`
}
