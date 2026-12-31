package notification

import (
	"context"

	"skipper-backend/internal/domain"
)

type Repository interface {
	List(ctx context.Context, userID uint, isRead *bool) (*domain.NotificationList, error)
	SetRead(ctx context.Context, userID, id uint, isRead bool) (*domain.NotificationReadResult, bool, error)
	Delete(ctx context.Context, userID, id uint) (*domain.NotificationDeleteResult, error)
}

type Events interface {
	NotificationCreated(userID uint, result domain.NotificationReadResult)
	NotificationUpdated(userID uint, result domain.NotificationReadResult)
	NotificationDeleted(userID uint, result domain.NotificationDeleteResult)
}
