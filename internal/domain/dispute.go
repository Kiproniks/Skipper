package domain

import "time"

const (
	DisputeOpen         = "open"
	DisputeClosed       = "closed"
	DisputeConsultation = "consultation"
	DisputeReview       = "review"
	DisputeUpheld       = "upheld"
	DisputeRejected     = "rejected"
	ChatDirect          = "direct"
	ChatDispute         = "dispute"
)

type Dispute struct {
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

type DisputeMutation struct {
	Dispute      Dispute
	Consultation *Consultation
	Changed      bool
}

type DisputeState struct {
	ID              uint
	Status          string
	MentorChatID    *uint
	MenteeChatID    *uint
	Decision        *string
	DecisionComment *string
}

func DisputeStateForUser(item Dispute, userID uint) DisputeState {
	output := DisputeState{
		ID:              item.ID,
		Status:          item.Status,
		Decision:        item.Decision,
		DecisionComment: item.DecisionComment,
	}
	assigned := item.AdminID != nil && *item.AdminID == userID
	if userID == item.MentorID || assigned {
		output.MentorChatID = item.MentorChatID
	}
	if (item.MenteeID != nil && userID == *item.MenteeID) || assigned {
		output.MenteeChatID = item.MenteeChatID
	}
	return output
}
