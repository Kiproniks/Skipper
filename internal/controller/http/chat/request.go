package chat

import "skipper-backend/internal/domain/files"

type OpenChatRequest struct {
	RecipientID int64 `json:"recipient_id"`
}

type SendMessageInput struct {
	File            *files.Input `json:"-"`
	UserID          uint         `json:"-"`
	ChatID          string       `json:"-"`
	Text            string       `json:"text"`
	ClientMessageID string       `json:"client_message_id"`
}

type MarkReadInput struct {
	UserID            uint   `json:"-"`
	ChatID            string `json:"-"`
	LastReadMessageID *int64 `json:"last_read_message_id"`
}
