package postgres

import "skipper-backend/internal/domain"

func helpRequestToDomain(row helpRequestRow) domain.HelpRequest {
	var industry *domain.DictionaryItem
	if row.IndustryID != nil {
		industry = &domain.DictionaryItem{
			ID:   *row.IndustryID,
			Name: *row.IndustryName,
		}
	}
	return domain.HelpRequest{
		ID: row.ID,
		Author: domain.HelpRequestAuthor{
			ID:        row.AuthorID,
			Name:      row.AuthorName,
			LastName:  row.AuthorLastName,
			AvatarKey: row.AuthorAvatarKey,
		},
		Title:       row.Title,
		Description: row.Description,
		Budget:      row.Budget,
		Industry:    industry,
		Deadline:    row.Deadline,
		Status:      row.Status,
		CreatedAt:   row.CreatedAt,
	}
}
