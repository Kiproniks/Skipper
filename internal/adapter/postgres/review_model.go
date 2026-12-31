package postgres

import "time"

type reviewRow struct {
	ID               uint
	ConsultationID   uint
	MentorID         uint
	AuthorID         uint
	AuthorName       string
	AuthorLastName   string
	AuthorAvatarKey  *string
	AuthorDisabledAt *time.Time
	Rating           int32
	Text             *string
	CreatedAt        time.Time
}
