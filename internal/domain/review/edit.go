package review

import (
	"context"

	"skipper-backend/internal/domain"
)

func (s *Service) Get(ctx context.Context, userID uint, canReadAny bool, rawID string) (*ReviewOutput, error) {
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}
	item, err := s.reviews.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if !canReadAny {
		err = domain.CheckOwner(userID, item.Author.ID)
		if err != nil {
			return nil, err
		}
	}
	return reviewToOutput(*item, s.avatarsURL)
}

func (s *Service) Update(ctx context.Context, userID uint, rawID string, input UpdateInput) (*ReviewOutput, error) {
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}
	input.Text = normalizeText(input.Text)
	err = validateUpdateInput(input)
	if err != nil {
		return nil, err
	}
	item, err := s.reviews.Update(ctx, userID, id, domain.ReviewChanges{
		Rating:       input.Rating,
		Text:         input.Text,
		TextProvided: input.TextProvided,
	})
	if err != nil {
		return nil, err
	}
	return reviewToOutput(*item, s.avatarsURL)
}
