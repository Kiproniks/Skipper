package review

import (
	"context"

	"skipper-backend/internal/domain"
)

type Repository interface {
	Get(ctx context.Context, id uint) (*domain.Review, error)
	Update(ctx context.Context, userID, id uint, changes domain.ReviewChanges) (*domain.Review, error)
	Create(ctx context.Context, review domain.Review) (*domain.Review, error)
}
