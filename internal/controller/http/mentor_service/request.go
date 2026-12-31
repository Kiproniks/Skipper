package mentorservice

type CreateServiceRequest struct {
	Title                  string `json:"title"`
	Description            string `json:"description"`
	SessionsCount          int32  `json:"sessions_count"`
	SessionDurationMinutes int32  `json:"session_duration_minutes"`
	PriceAmount            *int64 `json:"price_amount"`
	Currency               string `json:"currency"`
	IsActive               *bool  `json:"is_active"`
}

type PatchServiceRequest struct {
	Title                  *string `json:"title"`
	Description            *string `json:"description"`
	SessionsCount          *int32  `json:"sessions_count"`
	SessionDurationMinutes *int32  `json:"session_duration_minutes"`
	PriceAmount            *int64  `json:"price_amount"`
	Currency               *string `json:"currency"`
	IsActive               *bool   `json:"is_active"`
}
