package postgres

import "skipper-backend/internal/domain"

func reviewToDomain(row reviewRow) domain.Review {
	return domain.Review{
		ID:             row.ID,
		ConsultationID: row.ConsultationID,
		MentorID:       row.MentorID,
		Author: domain.ReviewAuthor{
			ID:         row.AuthorID,
			Name:       row.AuthorName,
			LastName:   row.AuthorLastName,
			AvatarKey:  row.AuthorAvatarKey,
			DisabledAt: row.AuthorDisabledAt,
		},
		Rating:    row.Rating,
		Text:      row.Text,
		CreatedAt: row.CreatedAt,
	}
}
