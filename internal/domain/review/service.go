package review

import (
	"context"
	"fmt"

	"skipper-backend/internal/domain"
)

type Service struct {
	reviews    Repository
	avatarsURL string
}

func NewService(reviews Repository, avatarsURL string) *Service {
	return &Service{reviews: reviews, avatarsURL: avatarsURL}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*ReviewOutput, error) {
	normalizeCreateInput(&input)
	err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	item, err := s.reviews.Create(ctx, createToDomain(input))
	if err != nil {
		return nil, fmt.Errorf("create review: %w", err)
	}
	if item == nil {
		return nil, domain.ErrNotFound
	}
	return reviewToOutput(*item, s.avatarsURL)
}
