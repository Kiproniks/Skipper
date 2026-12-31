package domain

import "time"

type MentorService struct {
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

type MentorServiceChanges struct {
	Title                  *string
	Description            *string
	SessionsCount          *int32
	SessionDurationMinutes *int32
	PriceAmount            *int64
	Currency               *string
	IsActive               *bool
}
