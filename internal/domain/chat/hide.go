package chat

import (
	"context"
	"fmt"

	"skipper-backend/internal/domain"
)

func (s *Service) Hide(ctx context.Context, rawChatID string, userID uint) error {
	chatID, err := domain.ParseBigIntID(rawChatID)
	if err != nil {
		return err
	}
	if userID == 0 {
		return domain.ErrUnauthorized
	}

	changed, err := s.chats.Hide(ctx, chatID, userID)
	if err != nil {
		return fmt.Errorf("hide chat: %w", err)
	}
	if changed {
		s.events.ChatHidden(userID, chatID)
	}
	return nil
}
