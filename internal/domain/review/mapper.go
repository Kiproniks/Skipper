package review

import (
	"fmt"

	"skipper-backend/internal/domain"
	"skipper-backend/pkg/links"
)

func createToDomain(input CreateInput) domain.Review {
	return domain.Review{
		ConsultationID: uint(*input.ConsultationID),
		Author: domain.ReviewAuthor{
			ID: input.UserID,
		},
		Rating: *input.Rating,
		Text:   input.Text,
	}
}

func reviewToOutput(item domain.Review, avatarsURL string) (*ReviewOutput, error) {
	author := AuthorOutput{
		ID:       item.Author.ID,
		Name:     item.Author.Name,
		LastName: item.Author.LastName,
	}
	if item.Author.DisabledAt != nil {
		author.Name = "Удалённый пользователь"
		author.LastName = ""
	} else if item.Author.AvatarKey != nil {
		avatarURL, err := links.GetObjectLink(avatarsURL, *item.Author.AvatarKey)
		if err != nil {
			return nil, fmt.Errorf("generate review author avatar URL: %w", err)
		}
		author.AvatarURL = avatarURL
	}
	return &ReviewOutput{
		ID:        item.ID,
		MentorID:  item.MentorID,
		Author:    author,
		Rating:    item.Rating,
		Text:      item.Text,
		CreatedAt: item.CreatedAt,
	}, nil
}
