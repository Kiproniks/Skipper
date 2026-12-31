package consultation

import (
	"context"
	"time"

	"skipper-backend/internal/domain"
)

type Repository interface {
	List(ctx context.Context, userID uint) ([]domain.Consultation, error)
	Get(ctx context.Context, id, userID uint) (*domain.Consultation, error)
	Conduct(ctx context.Context, id, userID uint) (*domain.Consultation, error)
	Confirm(ctx context.Context, id, userID uint) (*domain.Consultation, error)
	Cancel(ctx context.Context, id, userID uint, reason string) (*domain.Consultation, error)
	Progress(ctx context.Context, id, userID uint, completedSessionsCount int32) (*domain.Consultation, error)
	CompleteIfDue(ctx context.Context, id uint, awaitingSince time.Time) (*time.Time, error)
}
