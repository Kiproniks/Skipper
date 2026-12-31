package profile

import "encoding/json"

type PatchProfileRequest struct {
	MentorProfile *PatchMentorProfileRequest `json:"mentor_profile"`
}

type PatchMentorProfileRequest struct {
	Headline            *string             `json:"headline"`
	About               *string             `json:"about"`
	Contacts            []map[string]string `json:"contacts"`
	AcceptingNewClients *bool               `json:"accepting_new_clients"`
	HelpTopics          []string            `json:"help_topics"`
	SkillIDs            json.RawMessage     `json:"skill_ids"`
	IndustryIDs         json.RawMessage     `json:"industry_ids"`
	WorkExperience      json.RawMessage     `json:"work_experience"`
}
