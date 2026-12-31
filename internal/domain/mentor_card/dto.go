package mentorcard

type MentorCardsOutput struct {
	Items []MentorCardOutput
}

type MentorCardOutput struct {
	ID                  uint
	Name                string
	LastName            string
	AvatarURL           *string
	Headline            string
	AcceptingNewClients bool
	Skills              []SkillOutput
	Industries          []DictionaryItemOutput
	Stats               *MentorStatsOutput
}

type SkillOutput struct {
	ID       uint
	Name     string
	Synonyms []string
}

type DictionaryItemOutput struct {
	ID   uint
	Name string
}

type MentorStatsOutput struct {
	CompletedSessionsCount uint
	ReviewsCount           uint
	RatingAverage          *float64
}
