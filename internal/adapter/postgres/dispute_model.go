package postgres

import "time"

type disputeRow struct {
	ID              uint
	ConsultationID  *uint
	ReviewID        *uint
	MentorID        uint
	MenteeID        *uint
	OpenedBy        uint
	AdminID         *uint
	Reason          string
	Comment         *string
	Status          string
	CreatedAt       time.Time
	ClosedAt        *time.Time
	Decision        *string
	DecisionComment *string
	MentorChatID    *uint
	MenteeChatID    *uint
}
