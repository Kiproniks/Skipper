package chat

import (
	"context"
	"fmt"

	"skipper-backend/internal/domain"
)

func (s *Service) Open(ctx context.Context, input OpenChatInput) (uint, bool, error) {
	err := validateOpenChatInput(input)
	if err != nil {
		return 0, false, err
	}

	result, err := s.chats.Open(ctx, input.UserID, uint(input.RecipientID))
	if err != nil {
		return 0, false, fmt.Errorf("open chat: %w", err)
	}
	if result == nil || result.ChatID == 0 {
		return 0, false, domain.ErrNotFound
	}
	if result.Restored {
		s.events.ChatRestored(input.UserID, result.ChatID)
	}

	return result.ChatID, result.Created, nil
}
