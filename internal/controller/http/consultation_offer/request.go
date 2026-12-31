package consultationoffer

type CreateRequest struct {
	ChatID           *int64  `json:"chat_id"`
	Title            string  `json:"title"`
	Description      string  `json:"description"`
	StartsAt         *string `json:"starts_at"`
	DurationMinutes  *int32  `json:"duration_minutes"`
	Price            *int32  `json:"price"`
	ConsultationType string  `json:"consultation_type"`
	SessionsCount    *int32  `json:"sessions_count"`
}
