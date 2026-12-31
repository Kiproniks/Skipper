package postgres

import "skipper-backend/internal/domain"

func reportToDomain(row reportRow) domain.Report {
	item := domain.Report{
		ID:            row.ID,
		ReporterID:    row.ReporterID,
		TargetType:    row.TargetType,
		TargetID:      row.TargetID,
		TargetOwnerID: row.TargetOwnerID,
		Reason:        row.Reason,
		Status:        row.Status,
		AdminID:       row.AdminID,
		CreatedAt:     row.CreatedAt,
	}
	if row.DecidedAt != nil {
		item.Decision = &domain.ReportDecision{
			Action:    *row.DecisionAction,
			Comment:   *row.DecisionComment,
			Fields:    row.DecisionFields,
			DecidedAt: *row.DecidedAt,
		}
	}
	return item
}
