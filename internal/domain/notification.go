package domain

import "time"

const (
	NotificationReportResult        = "report_result"
	NotificationContentReportResult = "content_report_result"
)

type Notification struct {
	ID             uint
	Type           string
	ReportID       *uint
	TargetType     string
	TargetID       *uint
	Action         string
	Message        string
	Fields         []string
	ConsultationID *uint
	Reason         string
	CanReviewAgain bool
	IsRead         bool
	CreatedAt      time.Time
}

type NotificationList struct {
	Items       []Notification
	UnreadCount int64
}

type NotificationReadResult struct {
	Notification Notification
	UnreadCount  int64
}

type NotificationDeleteResult struct {
	NotificationID uint
	UnreadCount    int64
}

type NotificationDelivery struct {
	UserID uint
	Result NotificationReadResult
}

func (n *Notification) SetContentResult(action string, fields []string, consultationID *uint) {
	n.Action = action
	switch action {
	case ReportResetProfileFields:
		n.Fields = fields
		n.Message = "По результатам жалобы некоторые поля вашего профиля сброшены."
	case ReportDeleteReview:
		n.ConsultationID = consultationID
		n.Reason = "platform_rules_violation"
		n.CanReviewAgain = true
		n.Message = "Ваш отзыв удалён за нарушение правил платформы. Вы можете оставить новый отзыв по той же консультации с соблюдением правил."
	case ReportDismiss:
		n.Message = "Жалоба на ваш профиль отклонена."
		if n.TargetType == ReportReview {
			n.Message = "Жалоба на ваш отзыв отклонена."
		}
	}
}
