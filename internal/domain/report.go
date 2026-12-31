package domain

import "time"

const (
	ReportProfile = "profile"
	ReportReview  = "review"
	ReportArticle = "article"

	ReportNew      = "new"
	ReportInReview = "in_review"
	ReportClosed   = "closed"

	ReportDismiss            = "dismiss"
	ReportResetProfileFields = "reset_profile_fields"
	ReportDeleteReview       = "delete_review"
)

type Report struct {
	ID            uint
	ReporterID    uint
	TargetType    string
	TargetID      uint
	TargetOwnerID uint
	Reason        string
	Status        string
	AdminID       *uint
	Decision      *ReportDecision
	CreatedAt     time.Time
}

type ReportDecision struct {
	Action    string
	Comment   string
	Fields    []string
	DecidedAt time.Time
}

type ReportUpdate struct {
	Status   string
	Decision *ReportDecision
}

type ReportMutation struct {
	Report        Report
	Notifications []NotificationDelivery
}
