package user

import (
	"context"
	"skipper-backend/internal/domain"

	"github.com/google/uuid"
)

type UserRepository interface {
	GetByID(ctx context.Context, id uint) (*domain.User, error)
	UpdateUser(ctx context.Context, userID uint, changes domain.UserChanges) (*domain.User, error)
	DeleteUser(ctx context.Context, userID uint, expectedPasswordHash string) error
	GrantAdminRole(ctx context.Context, actorID, targetID uint) error
	SetAvatar(ctx context.Context, userID uint, uploadID uuid.UUID) error
	DeleteAvatar(ctx context.Context, userID uint) error
}

type PasswordService interface {
	Verify(password, hash string) (bool, error)
}
