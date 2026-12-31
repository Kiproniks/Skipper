package domain

import "time"

const (
	ConsultationOfferPending  = "pending"
	ConsultationOfferAccepted = "accepted"
	ConsultationOfferRejected = "rejected"
	ConsultationTypeSingle    = "single"
	ConsultationTypeSeries    = "series"
	ConsultationTypeGoal      = "goal"
)

type ConsultationOffer struct {
	ID               uint
	ChatID           uint
	MentorID         uint
	MenteeID         uint
	Title            string
	Description      string
	StartsAt         *time.Time
	DurationMinutes  *int32
	Price            *int32
	ConsultationType string
	SessionsCount    *int32
	Status           string
	CreatedAt        time.Time
	ExpiresAt        time.Time
	DecidedAt        *time.Time
}

type ConsultationOfferOutcome int

const (
	OfferOutcomeOK ConsultationOfferOutcome = iota
	OfferOutcomePendingExists
	OfferOutcomeUnavailable
	OfferOutcomeInvalidState
)

type ConsultationOfferResult struct {
	RestoredUserID *uint
	Offer          *ConsultationOffer
	Message        *ChatMessage
	Updated        bool
	Expired        []ConsultationOffer
	Outcome        ConsultationOfferOutcome
}
