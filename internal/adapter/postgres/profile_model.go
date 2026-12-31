package postgres

import "time"

type profileRow struct {
	UserID                 uint
	Headline               *string
	About                  *string
	Contacts               []map[string]string
	AcceptingNewClients    *bool
	Skills                 []skillRow
	HelpTopics             []string
	Industries             []dictionaryItemRow
	WorkExperience         []workExperienceRow
	CreatedAt              time.Time
	UpdatedAt              time.Time
	CompletedSessionsCount uint
	ReviewsCount           uint
	RatingAverage          *float64
	Reviews                []reviewRow
}
