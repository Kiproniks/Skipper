package auth

import (
	"time"

	"skipper-backend/internal/domain"
)

type Config struct {
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

type Service struct {
	users       UserRepository
	sessions    RefreshSessionRepository
	tickets     WebSocketTicketRepository
	tokens      TokenService
	passwords   PasswordService
	connections domain.SessionConnections

	accessTTL  time.Duration
	refreshTTL time.Duration
	now        func() time.Time
}

func NewService(
	userRepo UserRepository,
	refreshSessionRepo RefreshSessionRepository,
	ticketRepo WebSocketTicketRepository,
	tokenService TokenService,
	passService PasswordService,
	connections domain.SessionConnections,
	cfg Config,
) *Service {
	return &Service{
		users:       userRepo,
		sessions:    refreshSessionRepo,
		tickets:     ticketRepo,
		tokens:      tokenService,
		passwords:   passService,
		connections: connections,
		accessTTL:   cfg.AccessTTL,
		refreshTTL:  cfg.RefreshTTL,
		now:         time.Now,
	}
}
