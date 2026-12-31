package consultation

import "time"

type DisputeStateResponse struct {
	ID              uint    `json:"id"`
	Status          string  `json:"status"`
	MentorChatID    *uint   `json:"mentor_chat_id,omitempty"`
	MenteeChatID    *uint   `json:"mentee_chat_id,omitempty"`
	Decision        *string `json:"decision,omitempty"`
	DecisionComment *string `json:"decision_comment,omitempty"`
}

type ConsultationResponse struct {
	Dispute                *DisputeStateResponse `json:"dispute,omitempty"`
	ID                     uint                  `json:"id"`
	Offer                  OfferResponse         `json:"offer"`
	Status                 string                `json:"status"`
	CreatedAt              time.Time             `json:"created_at"`
	AwaitingSince          *time.Time            `json:"awaiting_since"`
	CompletedAt            *time.Time            `json:"completed_at"`
	CancellationReason     *string               `json:"cancellation_reason"`
	DisputeReason          *string               `json:"dispute_reason,omitempty"`
	SessionsCount          *int32                `json:"sessions_count,omitempty"`
	CompletedSessionsCount *int32                `json:"completed_sessions_count,omitempty"`
}

type OfferResponse struct {
	ID               uint       `json:"id"`
	ChatID           uint       `json:"chat_id"`
	MentorID         uint       `json:"mentor_id"`
	MenteeID         uint       `json:"mentee_id"`
	Title            string     `json:"title"`
	Description      string     `json:"description"`
	StartsAt         *time.Time `json:"starts_at"`
	DurationMinutes  *int32     `json:"duration_minutes"`
	Price            *int32     `json:"price"`
	ConsultationType string     `json:"consultation_type"`
	SessionsCount    *int32     `json:"sessions_count,omitempty"`
	Status           string     `json:"status"`
	CreatedAt        time.Time  `json:"created_at"`
	DecidedAt        *time.Time `json:"decided_at"`
}

type ListResponse struct {
	Items []ConsultationResponse `json:"items"`
}
