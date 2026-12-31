package domain

import "time"

type Review struct {
	ID             uint
	ConsultationID uint
	MentorID       uint
	Author         ReviewAuthor
	Rating         int32
	Text           *string
	CreatedAt      time.Time
}

type ReviewAuthor struct {
	ID         uint
	Name       string
	LastName   string
	AvatarKey  *string
	DisabledAt *time.Time
}

type ReviewChanges struct {
	Rating       *int32
	Text         *string
	TextProvided bool
}
