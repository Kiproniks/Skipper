package mentorapplication

import (
	"context"
	"fmt"

	"skipper-backend/pkg/links"
)

func (s *Service) ListAdminCards(ctx context.Context) ([]AdminApplicationCardOutput, error) {
	cards, err := s.applications.ListAdminCards(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]AdminApplicationCardOutput, len(cards))
	for i, card := range cards {
		var avatarURL *string
		if card.AvatarKey != nil {
			avatarURL, err = links.GetObjectLink(s.avatarsURL, *card.AvatarKey)
			if err != nil {
				return nil, fmt.Errorf("generate application author avatar URL: %w", err)
			}
		}

		items[i] = AdminApplicationCardOutput{
			ID: card.ID,
			Author: ApplicationAuthorOutput{
				ID:        card.AuthorID,
				Name:      card.AuthorName,
				LastName:  card.AuthorLastName,
				AvatarURL: avatarURL,
			},
			Industry:   card.Industry,
			Skills:     card.Skills,
			Status:     card.Status,
			ReviewerID: card.ReviewerID,
			CreatedAt:  card.CreatedAt,
			ReviewedAt: card.ReviewedAt,
		}
	}

	return items, nil
}
