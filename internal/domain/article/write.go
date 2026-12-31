package article

import (
	"context"
	"fmt"

	"skipper-backend/internal/domain"
)

func (s *Service) Create(ctx context.Context, input CreateInput) (*ArticleOutput, error) {
	title := normalizeArticleTitle(input.Title)
	err := validateCreateInput(input, title)
	if err != nil {
		return nil, err
	}
	item, err := s.articles.Create(ctx, domain.Article{
		Title:    *title,
		Content:  blocksToDomain(input.Content),
		CoverURL: input.CoverURL,
		Author:   domain.ArticleAuthor{ID: input.UserID},
	})
	if err != nil {
		return nil, fmt.Errorf("create article: %w", err)
	}
	return articleToOutput(*item, s.avatarsURL)
}

func (s *Service) Patch(ctx context.Context, input PatchInput) (*ArticleOutput, error) {
	id, err := domain.ParseBigIntID(input.ID)
	if err != nil {
		return nil, err
	}
	title := normalizeArticleTitle(input.Title)
	err = validatePatchInput(input, title)
	if err != nil {
		return nil, err
	}
	item, err := s.articles.Update(ctx, input.UserID, id, domain.ArticleChanges{
		Title:         title,
		Content:       blocksToDomain(input.Content),
		CoverURL:      input.CoverURL,
		CoverProvided: input.CoverProvided,
	})
	if err != nil {
		return nil, fmt.Errorf("update article: %w", err)
	}
	return articleToOutput(*item, s.avatarsURL)
}

func (s *Service) Delete(ctx context.Context, userID uint, rawID string) error {
	if userID == 0 {
		return domain.ErrUnauthorized
	}
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return err
	}
	err = s.articles.Delete(ctx, userID, id)
	if err != nil {
		return fmt.Errorf("delete article: %w", err)
	}
	return nil
}
