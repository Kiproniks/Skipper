package postgres

import "skipper-backend/internal/domain"

func consultationToDomain(row consultationRow) domain.Consultation {
	return domain.Consultation{
		ID:                     row.ID,
		Status:                 row.Status,
		CompletedSessionsCount: row.CompletedSessionsCount,
		CreatedAt:              row.CreatedAt,
		AwaitingSince:          row.AwaitingSince,
		CompletedAt:            row.CompletedAt,
		CancellationReason:     row.CancellationReason,
		DisputeReason:          row.DisputeReason,
		Offer:                  *consultationOfferToDomain(row.Offer),
	}
}
