package chat

import (
	"context"

	"skipper-backend/internal/domain"

	"github.com/google/uuid"
)

type Repository interface {
	CheckMessageUpload(ctx context.Context, chatID, userID uint, clientID string) error
	DownloadAttachment(ctx context.Context, chatID, userID, fileID uint) (*domain.StoredFile, error)
	Open(ctx context.Context, userID, recipientID uint) (*domain.ChatOpenResult, error)
	Hide(ctx context.Context, chatID, userID uint) (bool, error)
	ListByUserID(ctx context.Context, userID uint) ([]domain.ChatListItem, error)
	GetHistory(ctx context.Context, chatID, userID uint) (*domain.ChatHistory, error)
	SendMessage(ctx context.Context, message domain.ChatMessage, uploadID *uuid.UUID) (*domain.ChatMessageResult, error)
	MarkRead(ctx context.Context, state domain.ChatReadState) (*domain.ChatReadResult, error)
}

type Events interface {
	ChatHidden(userID, chatID uint)
	ChatRestored(userID, chatID uint)
	MessageCreated(participantIDs []uint, message domain.ChatMessage)
	ChatRead(participantIDs []uint, state domain.ChatReadState)
}
