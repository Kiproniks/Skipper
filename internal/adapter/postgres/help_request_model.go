package postgres

import "time"

type helpRequestRow struct {
	ID              uint
	AuthorID        uint
	AuthorName      string
	AuthorLastName  string
	AuthorAvatarKey *string
	Title           string
	Description     string
	Budget          *int32
	IndustryID      *uint
	IndustryName    *string
	Deadline        *time.Time
	Status          string
	CreatedAt       time.Time
}
