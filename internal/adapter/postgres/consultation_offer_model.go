package postgres

import "time"

type consultationOfferRow struct {
	ID               *uint
	ChatID           *uint
	MentorID         *uint
	MenteeID         *uint
	Title            *string
	Description      *string
	StartsAt         *time.Time
	DurationMinutes  *int32
	Price            *int32
	ConsultationType *string
	SessionsCount    *int32
	Status           *string
	CreatedAt        *time.Time
	ExpiresAt        *time.Time
	DecidedAt        *time.Time
}
