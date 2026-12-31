package postgres

import "time"

type userRow struct {
	ID           uint
	Name         string
	LastName     string
	Email        string
	PhoneNumber  *string
	PasswordHash string
	Role         string
	AvatarKey    *string
	DateOfBirth  *time.Time
	DisabledAt   *time.Time
	LastSeenAt   *time.Time
}
