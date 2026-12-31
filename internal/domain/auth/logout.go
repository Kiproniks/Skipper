package auth

import (
	"context"
	"fmt"
)

func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}

	sessionID, err := s.sessions.Revoke(ctx, hashRefreshToken(token))
	if err != nil {
		return fmt.Errorf("revoke refresh session: %w", err)
	}
	if sessionID != 0 {
		s.connections.CloseSession(sessionID)
	}

	return nil
}
