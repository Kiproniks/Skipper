package auth

import (
	"time"
)

type RegisterInput struct {
	Name     string `validate:"required,max=50"`
	LastName string `validate:"required,max=50"`
	Email    string `validate:"required,email,max=255"`
	Password string `validate:"required,min=8"`
}

type LoginInput struct {
	Email    string `validate:"required,email,max=255"`
	Password string `validate:"required,min=8"`
	Device   string `validate:"required"`
}

type ChangePasswordInput struct {
	UserID          uint   `validate:"gt=0"`
	CurrentPassword string `validate:"required"`
	NewPassword     string `validate:"required,min=8"`
}

type LoginOutput struct {
	AccessToken      string
	RefreshToken     string
	AccessExpiresIn  time.Duration
	RefreshExpiresAt time.Time
}

type TokenOutput struct {
	AccessToken      string
	RefreshToken     string
	AccessExpiresIn  time.Duration
	RefreshExpiresAt time.Time
}

type SessionInfo struct {
	ID         uint
	Device     string
	CreatedAt  time.Time
	LastUsedAt time.Time
	ExpiresAt  time.Time
	IsCurrent  *bool
}

type CreateWebSocketTicketInput struct {
	UserID          uint      `validate:"gt=0"`
	AccessExpiresAt time.Time `validate:"required"`
	RefreshToken    string    `validate:"required"`
}

type WebSocketTicketOutput struct {
	Ticket    string
	ExpiresIn int
}

type OpenWebSocketInput struct {
	Ticket string `validate:"required,len=43,base64rawurl"`
}

type WebSocketSessionInput struct {
	UserID    uint `validate:"gt=0"`
	SessionID uint `validate:"gt=0"`
}
