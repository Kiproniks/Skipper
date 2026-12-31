package dictionaries

type SkillsResponse struct {
	Skills []SkillResponse `json:"skills"`
}

type IndustriesResponse struct {
	Industries []IndustryResponse `json:"industries"`
}

type IndustryWithSkillsResponse struct {
	ID       uint            `json:"id"`
	Industry string          `json:"industry"`
	Skills   []SkillResponse `json:"skills"`
}

type SkillResponse struct {
	ID       uint     `json:"id"`
	Name     string   `json:"name"`
	Synonyms []string `json:"synonyms"`
}

type IndustryResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}
