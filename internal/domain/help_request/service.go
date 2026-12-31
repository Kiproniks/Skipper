package helprequest

import (
	"context"
	"fmt"

	"skipper-backend/internal/domain"
)

type Service struct {
	requests   Repository
	avatarsURL string
}

func NewService(requests Repository, avatarsURL string) *Service {
	return &Service{
		requests:   requests,
		avatarsURL: avatarsURL,
	}
}

func (s *Service) List(ctx context.Context, userID uint, canReadOpen bool) ([]HelpRequestOutput, error) {
	if userID == 0 {
		return nil, domain.ErrUnauthorized
	}
	items, err := s.requests.List(ctx, userID, canReadOpen)
	if err != nil {
		return nil, fmt.Errorf("list help requests: %w", err)
	}
	output := make([]HelpRequestOutput, len(items))
	for i, item := range items {
		result, err := helpRequestToOutput(item, s.avatarsURL)
		if err != nil {
			return nil, err
		}
		output[i] = *result
	}
	return output, nil
}

func (s *Service) Get(ctx context.Context, userID uint, canReadOpen bool, rawID string) (*HelpRequestOutput, error) {
	if userID == 0 {
		return nil, domain.ErrUnauthorized
	}
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}
	item, err := s.requests.GetByID(ctx, userID, id)
	if err != nil {
		return nil, fmt.Errorf("get help request: %w", err)
	}
	if item == nil {
		return nil, domain.ErrNotFound
	}
	err = domain.CheckHelpRequestRead(userID, canReadOpen, *item)
	if err != nil {
		return nil, err
	}
	return helpRequestToOutput(*item, s.avatarsURL)
}
