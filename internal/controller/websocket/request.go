package websocket

import "encoding/json"

type CommandRequest struct {
	Event     string          `json:"event"`
	RequestID json.RawMessage `json:"request_id"`
	Data      json.RawMessage `json:"data"`
}

type SendMessageRequest struct {
	ChatID          int64  `json:"chat_id"`
	Text            string `json:"text"`
	ClientMessageID string `json:"client_message_id"`
}

type ReadChatRequest struct {
	ChatID            int64  `json:"chat_id"`
	LastReadMessageID *int64 `json:"last_read_message_id"`
}

type NotificationReadRequest struct {
	ID     *int64 `json:"notification_id"`
	IsRead *bool  `json:"is_read"`
}

type NotificationDeleteRequest struct {
	ID *int64 `json:"notification_id"`
}
