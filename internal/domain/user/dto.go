package user

import "io"

type UserOutput struct {
	ID          uint
	Name        string
	LastName    string
	Email       string
	Role        string
	PhoneNumber *string
	DateOfBirth *string
	AvatarURL   *string
}

type PatchUserInput struct {
	ID                  uint    `validate:"required,gte=0"`
	Name                *string `validate:"omitempty,min=1,max=50"`
	LastName            *string `validate:"omitempty,min=1,max=50"`
	PhoneNumber         *string `validate:"omitempty,e164,startswith=+"`
	phoneNumberProvided bool
}

type AvatarInput struct {
	UserID uint `validate:"gt=0"`
	Avatar
}

type DeleteUserInput struct {
	UserID          uint   `validate:"required"`
	CurrentPassword string `validate:"required"`
}

type Avatar struct {
	Body          io.ReadSeeker `validate:"required"`
	ContentLength uint64
	ContentType   string
}
