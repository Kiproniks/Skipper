package chat

import (
	"context"
	"fmt"

	"skipper-backend/internal/domain"
)

func (s *Service) MarkRead(ctx context.Context, input MarkReadInput) (*domain.ChatReadState, bool, error) {
	chatID, err := domain.ParseBigIntID(input.ChatID)
	if err != nil {
		return nil, false, err
	}
	err = validateMarkReadInput(input)
	if err != nil {
		return nil, false, err
	}

	result, err := s.chats.MarkRead(ctx, markReadToDomain(chatID, input))
	if err != nil {
		return nil, false, fmt.Errorf("mark chat read: %w", err)
	}
	if result == nil {
		return nil, false, domain.ErrChatNotFound
	}

	if result.Advanced {
		s.events.ChatRead(result.ParticipantIDs, result.State)
	}

	return &result.State, result.Advanced, nil
}
