package mentorservice

import (
	"context"

	"skipper-backend/internal/domain"
)

type UserRepository interface {
	GetByID(ctx context.Context, id uint) (*domain.User, error)
}

type MentorServiceRepository interface {
	Create(ctx context.Context, service domain.MentorService) (*domain.MentorService, error)
	GetByID(ctx context.Context, id int32) (*domain.MentorService, error)
	ListByUserID(ctx context.Context, userID uint) ([]domain.MentorService, error)
	ListActiveByUserID(ctx context.Context, userID uint) ([]domain.MentorService, error)
	Update(ctx context.Context, userID uint, id int32, changes domain.MentorServiceChanges) (*domain.MentorService, error)
	Archive(ctx context.Context, userID uint, id int32) error
}
