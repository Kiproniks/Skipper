package notification

import "time"

type NotificationResponse struct {
	ID             uint      `json:"id"`
	Type           string    `json:"type"`
	ReportID       *uint     `json:"report_id,omitempty"`
	TargetType     string    `json:"target_type"`
	TargetID       *uint     `json:"target_id,omitempty"`
	Status         string    `json:"status"`
	Action         string    `json:"action,omitempty"`
	Message        string    `json:"message,omitempty"`
	Fields         []string  `json:"fields,omitempty"`
	ConsultationID *uint     `json:"consultation_id,omitempty"`
	Reason         string    `json:"reason,omitempty"`
	CanReviewAgain bool      `json:"can_review_again,omitempty"`
	IsRead         bool      `json:"is_read"`
	CreatedAt      time.Time `json:"created_at"`
}

type ListResponse struct {
	Items       []NotificationResponse `json:"items"`
	UnreadCount int64                  `json:"unread_count"`
}

type ReadResponse struct {
	Notification NotificationResponse `json:"notification"`
	UnreadCount  int64                `json:"unread_count"`
}

type DeleteResponse struct {
	NotificationID uint  `json:"notification_id"`
	UnreadCount    int64 `json:"unread_count"`
}
