package chat

import (
	"time"

	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/files"
)

type OpenChatInput struct {
	UserID      uint
	RecipientID int64 `validate:"gt=0"`
}

type SendMessageInput struct {
	File            *files.Input
	UserID          uint `validate:"gt=0"`
	ChatID          string
	Text            string `validate:"required,max=3000"`
	ClientMessageID string `validate:"required,uuid"`
}

type MarkReadInput struct {
	UserID            uint `validate:"gt=0"`
	ChatID            string
	LastReadMessageID *int64 `validate:"required,gt=0"`
}

type ChatsOutput struct {
	Items []ChatListItemOutput
}

type ChatListItemOutput struct {
	ID          uint
	CreatedAt   time.Time
	Participant ParticipantOutput
	LastMessage *domain.ChatMessage
	UnreadCount int64
}

type ParticipantOutput struct {
	ID        uint
	Name      string
	LastName  string
	AvatarURL *string
}
