package postgres

import "time"

type chatListRow struct {
	ID                  uint
	CreatedAt           time.Time
	ParticipantID       uint
	ParticipantName     string
	ParticipantLastName string
	ParticipantAvatar   *string
	LastMessage         chatMessageRow
	UnreadCount         int64
}

type chatMessageRow struct {
	Offer           consultationOfferRow
	ID              *uint
	ChatID          uint
	SenderID        *uint
	Type            *string
	Text            *string
	ClientMessageID *string
	CreatedAt       *time.Time
}

type chatAccessRow struct {
	Kind              string
	DisputeStatus     string
	ParticipantIDs    []uint
	PeerID            *uint
	InitiatorID       uint
	RecipientID       uint
	RecipientOpenedAt *time.Time
}

type chatReadStateRow struct {
	ChatID            uint
	ReaderID          uint
	LastReadMessageID uint
	UnreadCount       int64
}

type chatHistoryRow struct {
	Message           chatMessageRow
	SelfReadMessageID *uint
	PeerReadMessageID *uint
	UnreadCount       int64
}
