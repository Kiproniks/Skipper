package domain

type DictionaryItem struct {
	ID   uint
	Name string
}

type IndustrySkill struct {
	Industry DictionaryItem
	Skill    Skill
}

type Skill struct {
	ID       uint
	Name     string
	Synonyms []string
}

type SkillChanges struct {
	Name     *string
	Synonyms []string
}
