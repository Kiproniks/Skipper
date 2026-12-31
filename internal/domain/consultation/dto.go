package consultation

import (
	"time"

	"skipper-backend/internal/domain"
)

type ConsultationOutput struct {
	Dispute                *domain.DisputeState
	ID                     uint
	Offer                  domain.ConsultationOffer
	Status                 string
	CreatedAt              time.Time
	AwaitingSince          *time.Time
	CompletedAt            *time.Time
	CancellationReason     *string
	DisputeReason          *string
	SessionsCount          *int32
	CompletedSessionsCount *int32
}

type CancelInput struct {
	ID     string
	UserID uint
	Reason string `validate:"required,min=1,max=1000"`
}

type ProgressInput struct {
	ID                     string
	UserID                 uint
	CompletedSessionsCount *int32 `validate:"required,gte=0,lte=100"`
}
