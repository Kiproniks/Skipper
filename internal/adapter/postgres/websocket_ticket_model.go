package postgres

import "time"

type websocketTicketRow struct {
	TokenHash       []byte
	SessionID       uint
	AccessExpiresAt time.Time
	ExpiresAt       time.Time
}

type websocketSessionRow struct {
	UserID           uint
	SessionID        uint
	AccessExpiresAt  time.Time
	SessionExpiresAt time.Time
}
