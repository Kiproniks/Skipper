package chat

import (
	"context"
	"fmt"

	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/files"
)

type Service struct {
	files      *files.Service
	chats      Repository
	events     Events
	avatarsURL string
}

func NewService(chats Repository, events Events, avatarsURL string, fileService *files.Service) *Service {
	return &Service{
		chats:      chats,
		events:     events,
		avatarsURL: avatarsURL,
		files:      fileService,
	}
}

func (s *Service) List(ctx context.Context, userID uint) (*ChatsOutput, error) {
	items, err := s.chats.ListByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list chats: %w", err)
	}

	output := &ChatsOutput{
		Items: make([]ChatListItemOutput, len(items)),
	}
	for i, item := range items {
		output.Items[i], err = s.chatListItemToOutput(item)
		if err != nil {
			return nil, err
		}
	}

	return output, nil
}

func (s *Service) GetHistory(ctx context.Context, rawChatID string, userID uint) (*domain.ChatHistory, error) {
	chatID, err := domain.ParseBigIntID(rawChatID)
	if err != nil {
		return nil, err
	}

	history, err := s.chats.GetHistory(ctx, chatID, userID)
	if err != nil {
		return nil, fmt.Errorf("get chat history: %w", err)
	}
	if history == nil {
		return nil, domain.ErrChatNotFound
	}

	return history, nil
}
