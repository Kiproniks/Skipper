package auth

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	"skipper-backend/internal/domain"
)

func (s *Service) OpenWebSocket(ctx context.Context, input OpenWebSocketInput) (*domain.WebSocketSession, error) {
	err := validateWebSocketAuthInput(input)
	if err != nil {
		return nil, err
	}

	hash := sha256.Sum256([]byte(input.Ticket))
	session, err := s.tickets.Consume(ctx, hash[:])
	if err != nil {
		return nil, fmt.Errorf("consume websocket ticket: %w", err)
	}
	return session, nil
}

func (s *Service) CheckWebSocketSession(ctx context.Context, input WebSocketSessionInput) (time.Time, error) {
	err := validateWebSocketAuthInput(input)
	if err != nil {
		return time.Time{}, err
	}

	expiresAt, err := s.tickets.GetActiveSession(ctx, input.UserID, input.SessionID)
	if err != nil {
		return time.Time{}, fmt.Errorf("check websocket session: %w", err)
	}
	return expiresAt, nil
}
