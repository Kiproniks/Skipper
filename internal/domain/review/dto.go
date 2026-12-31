package review

import "time"

type CreateInput struct {
	UserID         uint    `validate:"gt=0"`
	ConsultationID *int64  `validate:"required,gt=0"`
	Rating         *int32  `validate:"required,gte=1,lte=5"`
	Text           *string `validate:"omitnil,max=3000"`
}

type ReviewOutput struct {
	ID        uint
	MentorID  uint
	Author    AuthorOutput
	Rating    int32
	Text      *string
	CreatedAt time.Time
}

type AuthorOutput struct {
	ID        uint
	Name      string
	LastName  string
	AvatarURL *string
}

type UpdateInput struct {
	Rating       *int32  `validate:"omitnil,gte=1,lte=5"`
	Text         *string `validate:"omitnil,max=3000"`
	TextProvided bool
}
