package domain

import "time"

const (
	DefaultUserRole = "mentee"
	MentorRole      = "mentor"
	AdminRole       = "admin"
	SuperuserRole   = "superuser"
)

type User struct {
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

type UserChanges struct {
	Name          *string
	LastName      *string
	Email         *string
	Role          *string
	PasswordHash  *string
	PhoneNumber   *string
	PhoneProvided bool
	DateOfBirth   *time.Time
}
