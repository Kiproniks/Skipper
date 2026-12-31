package domain

import "time"

type ChatListItem struct {
	ID          uint
	CreatedAt   time.Time
	Participant ChatParticipant
	LastMessage *ChatMessage
	UnreadCount int64
}

type ChatParticipant struct {
	ID        uint
	Name      string
	LastName  string
	AvatarKey *string
}

type ChatMessage struct {
	Attachments     []FileAttachment
	Offer           *ConsultationOffer
	ID              uint
	ChatID          uint
	SenderID        uint
	Type            string
	Text            string
	ClientMessageID *string
	CreatedAt       time.Time
}

type ChatHistory struct {
	Messages          []ChatMessage
	SelfReadMessageID *uint
	PeerReadMessageID *uint
	UnreadCount       int64
}

type ChatReadState struct {
	ChatID            uint
	ReaderID          uint
	LastReadMessageID uint
	UnreadCount       int64
}

type ChatMessageResult struct {
	Message        ChatMessage
	Created        bool
	ParticipantIDs []uint
	RestoredUserID *uint
}

type ChatOpenResult struct {
	ChatID   uint
	Created  bool
	Restored bool
}

type ChatReadResult struct {
	State          ChatReadState
	Advanced       bool
	ParticipantIDs []uint
}
