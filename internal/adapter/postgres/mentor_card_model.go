package postgres

type mentorCardRow struct {
	ID                     uint
	Name                   string
	LastName               string
	AvatarKey              *string
	Headline               string
	AcceptingNewClients    bool
	Skills                 []skillRow
	Industries             []dictionaryItemRow
	CompletedSessionsCount uint
	ReviewsCount           uint
	RatingAverage          *float64
}
