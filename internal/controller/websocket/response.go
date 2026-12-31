package websocket

import (
	"time"

	"skipper-backend/internal/controller/apierror"
)

type CommandSucceededResponse struct {
	Event     string `json:"event"`
	RequestID string `json:"request_id"`
	Data      any    `json:"data"`
}

type CommandFailedResponse struct {
	Event     string           `json:"event"`
	RequestID *string          `json:"request_id"`
	Error     apierror.Details `json:"error"`
}

type EventResponse struct {
	Event string `json:"event"`
	Data  any    `json:"data"`
}

type ChatVisibilityResponse struct {
	ChatID uint `json:"chat_id"`
}

type MessageAttachmentResponse struct {
	ID          uint   `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	SizeBytes   int64  `json:"size_bytes"`
}

type MessageResponse struct {
	Attachments []MessageAttachmentResponse `json:"attachments,omitempty"`
	Offer       *ConsultationOfferResponse  `json:"offer,omitempty"`
	ID          uint                        `json:"id"`
	ChatID      uint                        `json:"chat_id"`
	SenderID    uint                        `json:"sender_id"`
	Type        string                      `json:"type"`
	Text        string                      `json:"text,omitempty"`
	CreatedAt   time.Time                   `json:"created_at"`
}

type SendMessageResponse struct {
	ChatID  uint            `json:"chat_id"`
	Result  string          `json:"result"`
	Message MessageResponse `json:"message"`
}

type MessageCreatedResponse struct {
	ChatID  uint            `json:"chat_id"`
	Message MessageResponse `json:"message"`
}

type ReadChatResponse struct {
	ChatID            uint  `json:"chat_id"`
	ReaderID          uint  `json:"reader_id"`
	LastReadMessageID uint  `json:"last_read_message_id"`
	UnreadCount       int64 `json:"unread_count"`
}

type ChatReadResponse struct {
	ChatID            uint `json:"chat_id"`
	ReaderID          uint `json:"reader_id"`
	LastReadMessageID uint `json:"last_read_message_id"`
}

type ProposalUpdatedResponse struct {
	ChatID uint                      `json:"chat_id"`
	Offer  ConsultationOfferResponse `json:"offer"`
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

type DisputeUpdatedResponse struct {
	DisputeID  uint   `json:"dispute_id"`
	TargetType string `json:"target_type"`
	TargetID   uint   `json:"target_id"`
	Status     string `json:"status"`
}

type NotificationResponse struct {
	ID             uint      `json:"id"`
	Type           string    `json:"type"`
	ReportID       *uint     `json:"report_id,omitempty"`
	TargetType     string    `json:"target_type"`
	TargetID       *uint     `json:"target_id,omitempty"`
	Status         string    `json:"status"`
	Action         string    `json:"action,omitempty"`
	Message        string    `json:"message,omitempty"`
	Fields         []string  `json:"fields,omitempty"`
	ConsultationID *uint     `json:"consultation_id,omitempty"`
	Reason         string    `json:"reason,omitempty"`
	CanReviewAgain bool      `json:"can_review_again,omitempty"`
	IsRead         bool      `json:"is_read"`
	CreatedAt      time.Time `json:"created_at"`
}

type NotificationReadResponse struct {
	Notification NotificationResponse `json:"notification"`
	UnreadCount  int64                `json:"unread_count"`
}

type NotificationDeleteResponse struct {
	NotificationID uint  `json:"notification_id"`
	UnreadCount    int64 `json:"unread_count"`
}
