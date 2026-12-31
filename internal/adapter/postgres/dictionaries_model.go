package postgres

import "time"

type skillRow struct {
	ID       uint
	Name     string
	Synonyms []string
}

type dictionaryItemRow struct {
	ID   uint
	Name string
}

type workExperienceRow struct {
	ID          uint
	UserID      uint
	CompanyName string
	Position    string
	StartDate   time.Time
	EndDate     *time.Time
	Description *string
	SortOrder   int
}
