package dispute

import (
	"context"

	"skipper-backend/internal/domain"
)

type Repository interface {
	OpenConsultation(ctx context.Context, userID, id uint, input OpenInput) (*domain.DisputeMutation, error)
	OpenReview(ctx context.Context, userID, id uint, input OpenInput) (*domain.DisputeMutation, error)
	List(ctx context.Context, userID uint, admin bool, status string) ([]domain.Dispute, error)
	Get(ctx context.Context, userID, id uint) (*domain.Dispute, error)
	Update(ctx context.Context, userID, id uint, input UpdateInput) (*domain.DisputeMutation, error)
}

type Events interface {
	DisputeUpdated(dispute domain.Dispute)
}
