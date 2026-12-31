package auth

import (
	"context"
	"fmt"
)

func (s *Service) LogoutAll(ctx context.Context, userID uint) error {
	sessionIDs, err := s.sessions.RevokeAll(ctx, userID)
	if err != nil {
		return fmt.Errorf("revoke all user sessions: %w", err)
	}
	for _, sessionID := range sessionIDs {
		s.connections.CloseSession(sessionID)
	}

	return nil
}
