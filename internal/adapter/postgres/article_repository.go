package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ArticleRepository struct {
	pool *pgxpool.Pool
}

type articleReader interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func NewArticleRepository(pool *pgxpool.Pool) *ArticleRepository {
	return &ArticleRepository{pool: pool}
}

func (r *ArticleRepository) List(ctx context.Context, filter domain.ArticleFilter) ([]domain.Article, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT a.id, a.title, a.cover_url, u.id, u.name, u.last_name, u.avatar_key,
        a.visibility, a.moderation_status, a.moderation_reason, ar.id, a.published_at
        FROM articles a
        JOIN users u ON u.id = a.author_id AND u.disabled_at IS NULL
        LEFT JOIN article_reviews ar ON ar.article_id = a.id AND ar.status = 'pending_review'
            AND a.moderation_status = 'pending_review'
        WHERE a.deleted_at IS NULL
            AND ($1::bigint IS NULL OR a.author_id = $1)
            AND (a.visibility = 'published' OR $2::boolean)
        ORDER BY a.published_at DESC, a.id DESC
        LIMIT $3 OFFSET $4`,
		filter.MentorID,
		filter.IncludeHidden,
		filter.Limit,
		filter.Offset,
	)
	if err != nil {
		return nil, fmt.Errorf("query article cards: %w", classifyPostgresError(err))
	}
	defer rows.Close()

	items := make([]domain.Article, 0)
	for rows.Next() {
		var row articleRow
		err = rows.Scan(
			&row.ID,
			&row.Title,
			&row.CoverURL,
			&row.AuthorID,
			&row.AuthorName,
			&row.AuthorLastName,
			&row.AuthorAvatarKey,
			&row.Visibility,
			&row.ModerationStatus,
			&row.ModerationReason,
			&row.ReviewID,
			&row.PublishedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan article card: %w", classifyPostgresError(err))
		}
		items = append(items, articleToDomain(row))
	}
	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("read article cards: %w", classifyPostgresError(err))
	}
	return items, nil
}

func (r *ArticleRepository) GetByID(ctx context.Context, id uint) (*domain.Article, error) {
	return readArticle(ctx, r.pool, id)
}

func readArticle(ctx context.Context, reader articleReader, id uint) (*domain.Article, error) {
	var row articleRow
	err := reader.QueryRow(
		ctx,
		`SELECT a.id, a.title, a.content, a.cover_url, u.id, u.name, u.last_name, u.avatar_key,
        a.visibility, a.moderation_status, a.moderation_reason, ar.id, a.published_at
        FROM articles a
        JOIN users u ON u.id = a.author_id AND u.disabled_at IS NULL
        LEFT JOIN article_reviews ar ON ar.article_id = a.id AND ar.status = 'pending_review'
            AND a.moderation_status = 'pending_review'
        WHERE a.id = $1 AND a.deleted_at IS NULL`,
		id,
	).Scan(
		&row.ID,
		&row.Title,
		&row.Content,
		&row.CoverURL,
		&row.AuthorID,
		&row.AuthorName,
		&row.AuthorLastName,
		&row.AuthorAvatarKey,
		&row.Visibility,
		&row.ModerationStatus,
		&row.ModerationReason,
		&row.ReviewID,
		&row.PublishedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read article: %w", classifyPostgresError(err))
	}
	item := articleToDomain(row)
	item.Content, err = decodeArticleContent(row.Content)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func decodeArticleContent(rows []articleBlockRow) ([]domain.ArticleBlock, error) {
	blocks := make([]domain.ArticleBlock, len(rows))
	for i, row := range rows {
		blocks[i].Type = row.Type
		var err error
		if row.Type == domain.ArticleList {
			err = json.Unmarshal(row.Value, &blocks[i].Items)
		} else {
			err = json.Unmarshal(row.Value, &blocks[i].Text)
		}
		if err != nil {
			return nil, fmt.Errorf("decode article block %d: %w", i, err)
		}
	}
	return blocks, nil
}
