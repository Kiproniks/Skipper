package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"math"
	"time"

	"skipper-backend/internal/domain"
)

func (s *Service) CreateWebSocketTicket(ctx context.Context, input CreateWebSocketTicketInput) (WebSocketTicketOutput, error) {
	now := s.now().UTC()
	err := validateWebSocketTicketInput(input, now)
	if err != nil {
		return WebSocketTicketOutput{}, err
	}

	randomBytes := make([]byte, 32)
	_, err = rand.Read(randomBytes)
	if err != nil {
		return WebSocketTicketOutput{}, fmt.Errorf("generate websocket ticket: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(randomBytes)
	hash := sha256.Sum256([]byte(token))
	expiresAt := now.Add(30 * time.Second)
	if input.AccessExpiresAt.Before(expiresAt) {
		expiresAt = input.AccessExpiresAt
	}

	ticket, err := s.tickets.Create(ctx, input.UserID, hashRefreshToken(input.RefreshToken), domain.WebSocketTicket{
		TokenHash:       hash[:],
		AccessExpiresAt: input.AccessExpiresAt,
		ExpiresAt:       expiresAt,
	})
	if err != nil {
		return WebSocketTicketOutput{}, fmt.Errorf("create websocket ticket: %w", err)
	}

	expiresIn := int(math.Ceil(ticket.ExpiresAt.Sub(s.now().UTC()).Seconds()))
	if expiresIn <= 0 {
		return WebSocketTicketOutput{}, domain.ErrUnauthorized
	}
	return WebSocketTicketOutput{
		Ticket:    token,
		ExpiresIn: expiresIn,
	}, nil
}

func (s *Service) CleanupWebSocketTickets(ctx context.Context) error {
	err := s.tickets.DeleteExpired(ctx)
	if err != nil {
		return fmt.Errorf("delete expired websocket tickets: %w", err)
	}
	return nil
}
