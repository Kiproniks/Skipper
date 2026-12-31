package auth

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"
)

func (s *Service) ListSessions(ctx context.Context, userID uint, refreshToken string) ([]SessionInfo, error) {
	sessions, err := s.sessions.ListActiveByUserID(ctx, userID, s.now().UTC())
	if err != nil {
		return nil, fmt.Errorf("list active refresh sessions: %w", err)
	}

	currentIndex := -1
	if refreshToken != "" {
		hash := hashRefreshToken(refreshToken)
		for i, session := range sessions {
			if bytes.Equal(session.TokenHash, hash) {
				currentIndex = i
				break
			}
		}
	}

	result := make([]SessionInfo, len(sessions))
	for i, session := range sessions {
		result[i] = SessionInfo{
			ID:         session.ID,
			Device:     session.Device,
			CreatedAt:  session.CreatedAt,
			LastUsedAt: session.LastUsedAt,
			ExpiresAt:  session.ExpiresAt,
		}
		if currentIndex >= 0 {
			isCurrent := i == currentIndex
			result[i].IsCurrent = &isCurrent
		}
	}

	return result, nil
}

func (s *Service) DeleteSession(ctx context.Context, userID uint, sessionID int64, refreshToken string) (bool, error) {
	if sessionID <= 0 {
		return false, &domain.FieldError{
			Err:    domain.ErrValidation,
			Fields: map[string]string{"id": "must be a positive BIGINT ID"},
		}
	}

	deletedHash, err := s.sessions.RevokeActiveByID(ctx, userID, sessionID, s.now().UTC())
	if errors.Is(err, domain.ErrNotFound) {
		return false, domain.ErrSessionNotFound
	}
	if err != nil {
		return false, fmt.Errorf("revoke active refresh session: %w", err)
	}
	s.connections.CloseSession(uint(sessionID))
	return refreshToken != "" && bytes.Equal(deletedHash, hashRefreshToken(refreshToken)), nil
}
