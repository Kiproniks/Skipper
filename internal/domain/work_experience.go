package domain

import "time"

type WorkExperience struct {
	ID          uint
	UserID      uint
	CompanyName string
	Position    string
	StartDate   time.Time
	EndDate     *time.Time
	Description *string
	SortOrder   int
}
