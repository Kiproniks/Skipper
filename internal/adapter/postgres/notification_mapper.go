package postgres

import "skipper-backend/internal/domain"

func notificationToDomain(row notificationRow) domain.Notification {
	item := domain.Notification{
		ID:         row.ID,
		Type:       row.Type,
		TargetType: row.TargetType,
		IsRead:     row.IsRead,
		CreatedAt:  row.CreatedAt,
	}
	if row.Type == domain.NotificationReportResult {
		item.ReportID = &row.ReportID
		return item
	}

	item.TargetID = &row.TargetID
	item.SetContentResult(row.Action, row.Fields, row.ConsultationID)
	return item
}
