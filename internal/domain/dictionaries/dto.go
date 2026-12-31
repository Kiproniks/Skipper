package dictionaries

type SkillsOutput struct {
	Skills []SkillOutput
}

type IndustriesOutput struct {
	Industries []IndustryOutput
}

type SkillOutput struct {
	ID       uint
	Name     string
	Synonyms []string
}

type IndustryOutput struct {
	ID   uint
	Name string
}

type IndustryWithSkillsOutput struct {
	Industry IndustryOutput
	Skills   []SkillOutput
}

type CreateSkillInput struct {
	Name     string   `validate:"required,min=1"`
	Synonyms []string `validate:"omitnil,dive,min=1"`
}

type PatchSkillInput struct {
	ID       string
	Name     *string  `validate:"omitnil,min=1"`
	Synonyms []string `validate:"omitnil,dive,min=1"`
}

type CreateIndustryInput struct {
	Name string `validate:"required,min=1"`
}
