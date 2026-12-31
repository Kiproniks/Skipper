package domain

import "time"

const (
	ConsultationScheduled            = "scheduled"
	ConsultationAwaitingConfirmation = "awaiting_confirmation"
	ConsultationDisputed             = "disputed"
	ConsultationCompleted            = "completed"
	ConsultationCancelled            = "cancelled"
)

type Consultation struct {
	Dispute                *Dispute
	ID                     uint
	Offer                  ConsultationOffer
	Status                 string
	CompletedSessionsCount int32
	CreatedAt              time.Time
	AwaitingSince          *time.Time
	CompletedAt            *time.Time
	CancellationReason     *string
	DisputeReason          *string
}
