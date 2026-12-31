package chat

import (
	"context"
	"fmt"

	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/files"

	"github.com/google/uuid"
)

func (s *Service) SendMessage(ctx context.Context, input SendMessageInput) (*domain.ChatMessage, bool, error) {
	normalizeSendMessageInput(&input)

	chatID, err := domain.ParseBigIntID(input.ChatID)
	if err != nil {
		return nil, false, err
	}
	err = validateSendMessageInput(input)
	if err != nil {
		return nil, false, err
	}

	var uploadID *uuid.UUID
	if input.File != nil {
		err = s.chats.CheckMessageUpload(ctx, chatID, input.UserID, input.ClientMessageID)
		if err != nil {
			return nil, false, err
		}
		upload, err := s.files.Upload(ctx, input.UserID, domain.FileChat, []files.Input{*input.File})
		if err != nil {
			return nil, false, err
		}
		uploadID = &upload.ID
	}
	result, err := s.chats.SendMessage(ctx, sendMessageToDomain(chatID, input), uploadID)
	if uploadID != nil && (err != nil || result == nil || !result.Created) {
		s.files.Abort(ctx, *uploadID)
	}
	if err != nil {
		return nil, false, fmt.Errorf("send chat message: %w", err)
	}
	if result == nil {
		return nil, false, domain.ErrChatNotFound
	}

	if result.Created {
		if result.RestoredUserID != nil {
			s.events.ChatRestored(*result.RestoredUserID, result.Message.ChatID)
		}
		s.events.MessageCreated(result.ParticipantIDs, result.Message)
	}

	return &result.Message, result.Created, nil
}
