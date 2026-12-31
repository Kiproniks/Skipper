package postgres

import "time"

type mentorServiceRow struct {
	ID                     int32
	UserID                 uint
	Title                  string
	Description            string
	SessionsCount          int32
	SessionDurationMinutes int32
	PriceAmount            int64
	Currency               string
	IsActive               bool
	ArchivedAt             *time.Time
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

type mentorServiceListRow struct {
	Role string
	mentorServiceRow
}
