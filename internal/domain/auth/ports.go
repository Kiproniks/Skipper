package auth

import (
	"context"
	"skipper-backend/internal/domain"
	"time"
)

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	CheckUniquePhoneEmail(
		ctx context.Context,
		email string,
		phone *string,
	) (map[string]bool, error)
	GetByID(ctx context.Context, id uint) (*domain.User, error)
	ChangePassword(ctx context.Context, userID uint, expectedHash, newHash string) ([]uint, error)
}

type RefreshSessionRepository interface {
	Create(ctx context.Context, session *domain.RefreshSession, expectedPasswordHash string) error
	Revoke(ctx context.Context, hash []byte) (uint, error)
	GetByHash(ctx context.Context, hash []byte) (*domain.RefreshSession, error)
	Rotate(
		ctx context.Context,
		oldHash []byte,
		newHash []byte,
		newExpiresAt time.Time,
		now time.Time,
	) (*domain.RefreshSession, error)
	RevokeAll(ctx context.Context, userId uint) ([]uint, error)
	ListActiveByUserID(ctx context.Context, userID uint, now time.Time) ([]domain.RefreshSession, error)
	RevokeActiveByID(ctx context.Context, userID uint, sessionID int64, now time.Time) ([]byte, error)
}

type WebSocketTicketRepository interface {
	Create(ctx context.Context, userID uint, refreshHash []byte, ticket domain.WebSocketTicket) (*domain.WebSocketTicket, error)
	DeleteExpired(ctx context.Context) error
	Consume(ctx context.Context, hash []byte) (*domain.WebSocketSession, error)
	GetActiveSession(ctx context.Context, userID, sessionID uint) (time.Time, error)
}

type TokenService interface {
	GenerateAccessToken(userID uint, role string) (string, error)
}

type PasswordService interface {
	Hash(password string) (string, error)
	Verify(password, hash string) (bool, error)
}
