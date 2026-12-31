package consultationoffer

import "time"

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
	Items []OfferResponse `json:"items"`
}
