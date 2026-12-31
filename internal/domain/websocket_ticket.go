package domain

import "time"

type WebSocketTicket struct {
	TokenHash       []byte
	SessionID       uint
	AccessExpiresAt time.Time
	ExpiresAt       time.Time
}

type WebSocketSession struct {
	UserID           uint
	SessionID        uint
	AccessExpiresAt  time.Time
	SessionExpiresAt time.Time
}

type SessionConnections interface {
	CloseSession(sessionID uint)
	CloseUser(userID uint)
}
