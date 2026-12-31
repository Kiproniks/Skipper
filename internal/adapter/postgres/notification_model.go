package postgres

import "time"

type notificationRow struct {
	ID             uint
	Type           string
	ReportID       uint
	TargetType     string
	TargetID       uint
	Action         string
	Fields         []string
	ConsultationID *uint
	IsRead         bool
	CreatedAt      time.Time
}
