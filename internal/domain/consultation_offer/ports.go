package consultationoffer

import (
	"context"
	"time"

	"skipper-backend/internal/domain"
)

type Repository interface {
	Create(ctx context.Context, offer domain.ConsultationOffer) (*domain.ConsultationOfferResult, error)
	List(ctx context.Context, userID uint) ([]domain.ConsultationOffer, error)
	Get(ctx context.Context, id, userID uint) (*domain.ConsultationOffer, error)
	Accept(ctx context.Context, id, userID uint) (*domain.ConsultationOfferResult, error)
	Reject(ctx context.Context, id, userID uint) (*domain.ConsultationOfferResult, error)
	Expire(ctx context.Context, limit int) ([]domain.ConsultationOffer, error)
	NextExpiration(ctx context.Context) (*time.Time, error)
}

type Events interface {
	ChatRestored(userID, chatID uint)
	MessageCreated(participantIDs []uint, message domain.ChatMessage)
	ProposalUpdated(participantIDs []uint, offer domain.ConsultationOffer)
}
