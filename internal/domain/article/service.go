package article

import (
	"context"
	"fmt"

	"skipper-backend/internal/domain"
)

type Service struct {
	articles   Repository
	avatarsURL string
}

func NewService(articles Repository, avatarsURL string) *Service {
	return &Service{articles: articles, avatarsURL: avatarsURL}
}

func (s *Service) List(ctx context.Context, input ListInput) (*ListOutput, error) {
	filter, err := normalizeListInput(input)
	if err != nil {
		return nil, err
	}
	err = validateListFilter(filter)
	if err != nil {
		return nil, err
	}
	err = checkHiddenListAccess(input.UserID, filter)
	if err != nil {
		return nil, err
	}
	items, err := s.articles.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list articles: %w", err)
	}
	return articlesToOutput(items, filter.IncludeHidden, s.avatarsURL)
}

func (s *Service) Get(ctx context.Context, userID uint, canModerate bool, rawID string) (*ArticleOutput, error) {
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}
	item, err := s.articles.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get article: %w", err)
	}
	if item == nil {
		return nil, domain.ErrNotFound
	}
	err = checkReadAccess(userID, canModerate, *item)
	if err != nil {
		return nil, err
	}
	return articleToOutput(*item, s.avatarsURL)
}
