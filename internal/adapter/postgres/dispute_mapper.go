package postgres

import "skipper-backend/internal/domain"

func disputeToDomain(row disputeRow) domain.Dispute {
	return domain.Dispute(row)
}
