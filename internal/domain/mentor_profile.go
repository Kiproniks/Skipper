package domain

import "time"

type MentorProfile struct {
	Stats               MentorStats
	Reviews             []Review
	UserID              uint
	Headline            string
	About               string
	Contacts            []ProfileContact
	AcceptingNewClients bool
	Skills              []Skill
	HelpTopics          []string
	Industries          []DictionaryItem
	WorkExperience      []WorkExperience
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type MentorProfileChanges struct {
	Headline            *string
	About               *string
	Contacts            []ProfileContact
	AcceptingNewClients *bool
	HelpTopics          []string
	WorkExperience      []MentorApplicationExperience
}

type ProfileContact struct {
	Service string
	URL     string
}
