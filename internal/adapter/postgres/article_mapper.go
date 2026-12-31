package postgres

import "skipper-backend/internal/domain"

func articleToDomain(row articleRow) domain.Article {
	item := domain.Article{
		ID:       row.ID,
		Title:    row.Title,
		CoverURL: row.CoverURL,
		Author: domain.ArticleAuthor{
			ID:        row.AuthorID,
			Name:      row.AuthorName,
			LastName:  row.AuthorLastName,
			AvatarKey: row.AuthorAvatarKey,
		},
		Visibility:  row.Visibility,
		PublishedAt: row.PublishedAt,
	}
	if row.ModerationStatus != nil && row.ModerationReason != nil {
		item.Moderation = &domain.ArticleModeration{
			Status:   *row.ModerationStatus,
			Reason:   *row.ModerationReason,
			ReviewID: row.ReviewID,
		}
	}
	return item
}

func articleContentToRow(blocks []domain.ArticleBlock) any {
	if blocks == nil {
		return nil
	}
	rows := make([]map[string]any, len(blocks))
	for i, block := range blocks {
		var value any = block.Text
		if block.Type == domain.ArticleList {
			value = block.Items
		}
		rows[i] = map[string]any{"type": block.Type, "value": value}
	}
	return rows
}
