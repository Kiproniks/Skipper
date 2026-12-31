package dictionaries

type CreateSkillRequest struct {
	Name     string   `json:"name"`
	Synonyms []string `json:"synonyms"`
}

type PatchSkillRequest struct {
	Name     *string  `json:"name"`
	Synonyms []string `json:"synonyms"`
}

type CreateIndustryRequest struct {
	Name string `json:"name"`
}
