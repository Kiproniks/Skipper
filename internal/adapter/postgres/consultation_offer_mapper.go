package postgres

import "skipper-backend/internal/domain"

func consultationOfferToDomain(row consultationOfferRow) *domain.ConsultationOffer {
	if row.ID == nil {
		return nil
	}
	return &domain.ConsultationOffer{
		ID: *row.ID, ChatID: *row.ChatID, MentorID: *row.MentorID, MenteeID: *row.MenteeID,
		Title: *row.Title, Description: *row.Description, StartsAt: row.StartsAt,
		DurationMinutes: row.DurationMinutes, Price: row.Price, ConsultationType: *row.ConsultationType,
		SessionsCount: row.SessionsCount, Status: *row.Status, CreatedAt: *row.CreatedAt,
		ExpiresAt: *row.ExpiresAt, DecidedAt: row.DecidedAt,
	}
}
