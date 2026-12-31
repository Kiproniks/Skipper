package report

import (
	"context"

	"skipper-backend/internal/domain"
)

type Repository interface {
	Create(ctx context.Context, item domain.Report) (*domain.Report, error)
	ListOwn(ctx context.Context, userID uint) ([]domain.Report, error)
	GetOwn(ctx context.Context, userID, id uint) (*domain.Report, error)
	ListAdmin(ctx context.Context, filter AdminFilter) ([]domain.Report, error)
	GetAdmin(ctx context.Context, id uint) (*domain.Report, error)
	Update(ctx context.Context, adminID, id uint, update domain.ReportUpdate) (*domain.ReportMutation, error)
}

type Events interface {
	NotificationCreated(userID uint, result domain.NotificationReadResult)
}
