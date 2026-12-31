package helprequest

import (
	"context"

	"skipper-backend/internal/domain"
)

type Repository interface {
	List(ctx context.Context, userID uint, canReadOpen bool) ([]domain.HelpRequest, error)
	GetByID(ctx context.Context, userID, id uint) (*domain.HelpRequest, error)
	Create(ctx context.Context, item domain.HelpRequest) (*domain.HelpRequest, error)
	Update(ctx context.Context, userID, id uint, changes domain.HelpRequestChanges) (*domain.HelpRequest, error)
	Delete(ctx context.Context, userID, id uint) error
}
