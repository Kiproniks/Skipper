package postgres

import "skipper-backend/internal/domain"

func mentorServiceToDomain(row mentorServiceRow) domain.MentorService {
	return domain.MentorService{
		ID:                     row.ID,
		UserID:                 row.UserID,
		Title:                  row.Title,
		Description:            row.Description,
		SessionsCount:          row.SessionsCount,
		SessionDurationMinutes: row.SessionDurationMinutes,
		PriceAmount:            row.PriceAmount,
		Currency:               row.Currency,
		IsActive:               row.IsActive,
		ArchivedAt:             row.ArchivedAt,
		CreatedAt:              row.CreatedAt,
		UpdatedAt:              row.UpdatedAt,
	}
}

func mentorServiceToRow(service domain.MentorService) mentorServiceRow {
	return mentorServiceRow{
		ID:                     service.ID,
		UserID:                 service.UserID,
		Title:                  service.Title,
		Description:            service.Description,
		SessionsCount:          service.SessionsCount,
		SessionDurationMinutes: service.SessionDurationMinutes,
		PriceAmount:            service.PriceAmount,
		Currency:               service.Currency,
		IsActive:               service.IsActive,
		ArchivedAt:             service.ArchivedAt,
		CreatedAt:              service.CreatedAt,
		UpdatedAt:              service.UpdatedAt,
	}
}

func mentorServiceChangesToRow(changes domain.MentorServiceChanges) mentorServiceRow {
	row := mentorServiceRow{}
	if changes.SessionsCount != nil {
		row.SessionsCount = *changes.SessionsCount
	}
	if changes.SessionDurationMinutes != nil {
		row.SessionDurationMinutes = *changes.SessionDurationMinutes
	}
	if changes.Title != nil {
		row.Title = *changes.Title
	}
	if changes.Description != nil {
		row.Description = *changes.Description
	}
	if changes.PriceAmount != nil {
		row.PriceAmount = *changes.PriceAmount
	}
	if changes.Currency != nil {
		row.Currency = *changes.Currency
	}
	if changes.IsActive != nil {
		row.IsActive = *changes.IsActive
	}
	return row
}
