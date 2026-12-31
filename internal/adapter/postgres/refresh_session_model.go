package postgres

import "time"

type refreshSessionRow struct {
	ID         uint
	UserID     uint
	TokenHash  []byte
	ExpiresAt  time.Time
	CreatedAt  time.Time
	Device     string
	LastUsedAt time.Time
}
