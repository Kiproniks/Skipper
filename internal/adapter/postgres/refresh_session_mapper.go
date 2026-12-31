package postgres

import "skipper-backend/internal/domain"

func refreshSessionToDomain(row refreshSessionRow) domain.RefreshSession {
	return domain.RefreshSession{
		ID:         row.ID,
		UserID:     row.UserID,
		TokenHash:  row.TokenHash,
		ExpiresAt:  row.ExpiresAt,
		CreatedAt:  row.CreatedAt,
		Device:     row.Device,
		LastUsedAt: row.LastUsedAt,
	}
}

func refreshSessionToRow(session domain.RefreshSession) refreshSessionRow {
	return refreshSessionRow{
		ID:         session.ID,
		UserID:     session.UserID,
		TokenHash:  session.TokenHash,
		ExpiresAt:  session.ExpiresAt,
		CreatedAt:  session.CreatedAt,
		Device:     session.Device,
		LastUsedAt: session.LastUsedAt,
	}
}
