package domain

type MentorCard struct {
	Stats               MentorStats
	ID                  uint
	Name                string
	LastName            string
	AvatarKey           *string
	Headline            string
	AcceptingNewClients bool
	Skills              []Skill
	Industries          []DictionaryItem
}
