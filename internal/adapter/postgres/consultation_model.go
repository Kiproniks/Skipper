package postgres

import "time"

type consultationRow struct {
	ID                     uint
	Status                 string
	CompletedSessionsCount int32
	CreatedAt              time.Time
	AwaitingSince          *time.Time
	CompletedAt            *time.Time
	CancellationReason     *string
	DisputeReason          *string
	Offer                  consultationOfferRow
}
