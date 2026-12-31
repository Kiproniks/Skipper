package domain

import "time"

type MentorApplicationCard struct {
	ID             uint
	AuthorID       uint
	AuthorName     string
	AuthorLastName string
	AvatarKey      *string
	Industry       DictionaryItem
	Skills         []MentorApplicationSkill
	Status         MentorApplicationStatus
	ReviewerID     *uint
	CreatedAt      time.Time
	ReviewedAt     *time.Time
}
