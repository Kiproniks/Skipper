package chat

import (
	"time"
)

type OpenChatResponse struct {
	ID uint `json:"id"`
}

type ChatsResponse struct {
	Items []ChatListItemResponse `json:"items"`
}

type ChatListItemResponse struct {
	ID          uint                    `json:"id"`
	CreatedAt   time.Time               `json:"created_at"`
	Participant ChatParticipantResponse `json:"participant"`
	LastMessage *ChatMessageResponse    `json:"last_message,omitempty"`
	UnreadCount int64                   `json:"unread_count"`
}

type ChatParticipantResponse struct {
	ID        uint    `json:"id"`
	Name      string  `json:"name"`
	LastName  string  `json:"last_name"`
	AvatarURL *string `json:"avatar_url"`
}

type MessageAttachmentResponse struct {
	ID          uint   `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	SizeBytes   int64  `json:"size_bytes"`
}

type AttachmentDownloadResponse struct {
	DownloadURL string     `json:"download_url"`
	ExpiresAt   *time.Time `json:"expires_at"`
}

type ChatMessageResponse struct {
	Attachments []MessageAttachmentResponse `json:"attachments,omitempty"`
	Offer       *ConsultationOfferResponse  `json:"offer,omitempty"`
	ID          uint                        `json:"id"`
	ChatID      uint                        `json:"chat_id"`
	SenderID    uint                        `json:"sender_id"`
	Type        string                      `json:"type"`
	Text        string                      `json:"text,omitempty"`
	CreatedAt   time.Time                   `json:"created_at"`
}

type ChatHistoryResponse struct {
	Messages    []ChatMessageResponse `json:"messages"`
	ReadState   ChatReadStateResponse `json:"read_state"`
	UnreadCount int64                 `json:"unread_count"`
}

type ChatReadStateResponse struct {
	Self ChatReadCursorResponse `json:"self"`
	Peer ChatReadCursorResponse `json:"peer"`
}

type ChatReadCursorResponse struct {
	LastReadMessageID *uint `json:"last_read_message_id"`
}

type MarkReadResponse struct {
	ChatID            uint  `json:"chat_id"`
	ReaderID          uint  `json:"reader_id"`
	LastReadMessageID uint  `json:"last_read_message_id"`
	UnreadCount       int64 `json:"unread_count"`
}

type ConsultationOfferResponse struct {
	ID               uint       `json:"id"`
	ChatID           uint       `json:"chat_id"`
	MentorID         uint       `json:"mentor_id"`
	MenteeID         uint       `json:"mentee_id"`
	Title            string     `json:"title"`
	Description      string     `json:"description"`
	StartsAt         *time.Time `json:"starts_at"`
	DurationMinutes  *int32     `json:"duration_minutes"`
	Price            *int32     `json:"price"`
	ConsultationType string     `json:"consultation_type"`
	SessionsCount    *int32     `json:"sessions_count,omitempty"`
	Status           string     `json:"status"`
	CreatedAt        time.Time  `json:"created_at"`
	DecidedAt        *time.Time `json:"decided_at"`
}
