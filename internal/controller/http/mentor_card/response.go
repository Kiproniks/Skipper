package mentorcard

type MentorCardsResponse struct {
	Items []MentorCardResponse `json:"items"`
}

type MentorCardResponse struct {
	ID                  uint                     `json:"id"`
	Name                string                   `json:"name"`
	LastName            string                   `json:"last_name"`
	AvatarURL           *string                  `json:"avatar_url"`
	Headline            string                   `json:"headline"`
	AcceptingNewClients bool                     `json:"accepting_new_clients"`
	Skills              []SkillResponse          `json:"skills"`
	Industries          []DictionaryItemResponse `json:"industries"`
	Stats               *MentorStatsResponse     `json:"stats"`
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

type MentorStatsResponse struct {
	CompletedSessionsCount uint     `json:"completed_sessions_count"`
	ReviewsCount           uint     `json:"reviews_count"`
	RatingAverage          *float64 `json:"rating_average"`
}
