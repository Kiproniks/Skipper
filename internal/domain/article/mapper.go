package article

import (
	"fmt"

	"skipper-backend/internal/domain"
	"skipper-backend/pkg/links"
)

func authorToOutput(author domain.ArticleAuthor, avatarsURL string) (AuthorOutput, error) {
	output := AuthorOutput{ID: author.ID, Name: author.Name, LastName: author.LastName}
	if author.AvatarKey != nil {
		url, err := links.GetObjectLink(avatarsURL, *author.AvatarKey)
		if err != nil {
			return output, fmt.Errorf("generate article author avatar URL: %w", err)
		}
		output.AvatarURL = url
	}
	return output, nil
}

func articleToOutput(item domain.Article, avatarsURL string) (*ArticleOutput, error) {
	author, err := authorToOutput(item.Author, avatarsURL)
	if err != nil {
		return nil, err
	}
	return &ArticleOutput{
		ID:          item.ID,
		Title:       item.Title,
		Content:     item.Content,
		CoverURL:    item.CoverURL,
		Author:      author,
		Visibility:  item.Visibility,
		Moderation:  item.Moderation,
		PublishedAt: item.PublishedAt.UTC(),
	}, nil
}

func articlesToOutput(items []domain.Article, includeHidden bool, avatarsURL string) (*ListOutput, error) {
	output := &ListOutput{Items: make([]CardOutput, len(items))}
	for i, item := range items {
		author, err := authorToOutput(item.Author, avatarsURL)
		if err != nil {
			return nil, err
		}
		output.Items[i] = CardOutput{
			ID:          item.ID,
			Title:       item.Title,
			CoverURL:    item.CoverURL,
			Author:      author,
			PublishedAt: item.PublishedAt.UTC(),
		}
		if includeHidden {
			output.Items[i].Visibility = item.Visibility
			output.Items[i].Moderation = item.Moderation
		}
	}
	return output, nil
}

func blocksToDomain(input []BlockInput) []domain.ArticleBlock {
	if input == nil {
		return nil
	}
	blocks := make([]domain.ArticleBlock, len(input))
	for i, block := range input {
		blocks[i].Type = block.Type
		switch value := block.Value.(type) {
		case string:
			blocks[i].Text = value
		case []string:
			blocks[i].Items = append([]string{}, value...)
		case []any:
			blocks[i].Items = make([]string, len(value))
			for j, item := range value {
				blocks[i].Items[j] = item.(string)
			}
		}
	}
	return blocks
}
