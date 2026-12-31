package dispute

import "time"

type DisputeResponse struct {
	ID              uint       `json:"id"`
	TargetType      string     `json:"target_type"`
	TargetID        uint       `json:"target_id"`
	Status          string     `json:"status"`
	MentorID        uint       `json:"mentor_id"`
	MenteeID        *uint      `json:"mentee_id,omitempty"`
	OpenedBy        uint       `json:"opened_by"`
	AdminID         *uint      `json:"admin_id,omitempty"`
	MentorChatID    *uint      `json:"mentor_chat_id,omitempty"`
	MenteeChatID    *uint      `json:"mentee_chat_id,omitempty"`
	ChatID          *uint      `json:"chat_id,omitempty"`
	Reason          string     `json:"reason"`
	Comment         *string    `json:"comment,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	ClosedAt        *time.Time `json:"closed_at,omitempty"`
	Decision        *string    `json:"decision,omitempty"`
	DecisionComment *string    `json:"decision_comment,omitempty"`
}

type ListResponse struct {
	Items []DisputeResponse `json:"items"`
}
