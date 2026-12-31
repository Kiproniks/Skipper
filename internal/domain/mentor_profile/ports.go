package profile

import (
	"context"

	"skipper-backend/internal/domain"
)

type UserRepository interface {
	GetByID(ctx context.Context, id uint) (*domain.User, error)
}

type Presence interface {
	IsOnline(userID uint) bool
}

type MentorProfileRepository interface {
	GetByUserID(ctx context.Context, userID uint) (*domain.MentorProfile, error)
	Update(ctx context.Context, userID uint, changes domain.MentorProfileChanges) (*domain.MentorProfile, error)
}

type MentorServiceRepository interface {
	ListActiveByUserID(ctx context.Context, userID uint) ([]domain.MentorService, error)
}
