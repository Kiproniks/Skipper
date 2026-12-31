package postgres

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *ArticleRepository) Create(ctx context.Context, item domain.Article) (*domain.Article, error) {
	var created *domain.Article
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		role, err := lockArticleActor(ctx, tx, item.Author.ID)
		if err != nil {
			return err
		}
		err = domain.CheckArticleCreate(role)
		if err != nil {
			return err
		}
		var id uint
		err = tx.QueryRow(
			ctx,
			`INSERT INTO articles (author_id, title, content, cover_url)
            VALUES ($1, $2, $3::jsonb, $4) RETURNING id`,
			item.Author.ID,
			item.Title,
			articleContentToRow(item.Content),
			item.CoverURL,
		).Scan(&id)
		if err != nil {
			return fmt.Errorf("insert article: %w", err)
		}
		created, err = readArticle(ctx, tx, id)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("create article transaction: %w", classifyPostgresError(err))
	}
	return created, nil
}

func (r *ArticleRepository) Update(ctx context.Context, userID, id uint, changes domain.ArticleChanges) (*domain.Article, error) {
	var updated *domain.Article
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		_, err := lockArticleActor(ctx, tx, userID)
		if err != nil {
			return err
		}
		authorID, moderationStatus, err := lockArticle(ctx, tx, id)
		if err != nil {
			return err
		}
		err = domain.CheckArticleUpdate(userID, authorID, moderationStatus)
		if err != nil {
			return err
		}
		_, err = tx.Exec(
			ctx,
			`UPDATE articles
            SET title = COALESCE($2::text, title), content = COALESCE($3::jsonb, content),
                cover_url = CASE WHEN $4::boolean THEN $5::text ELSE cover_url END,
                updated_at = clock_timestamp()
            WHERE id = $1`,
			id,
			changes.Title,
			articleContentToRow(changes.Content),
			changes.CoverProvided,
			changes.CoverURL,
		)
		if err != nil {
			return fmt.Errorf("update article fields: %w", err)
		}
		updated, err = readArticle(ctx, tx, id)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("update article transaction: %w", classifyPostgresError(err))
	}
	return updated, nil
}

func (r *ArticleRepository) Delete(ctx context.Context, userID, id uint) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		_, err := lockArticleActor(ctx, tx, userID)
		if err != nil {
			return err
		}
		authorID, _, err := lockArticle(ctx, tx, id)
		if err != nil {
			return err
		}
		err = domain.CheckOwner(userID, authorID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(
			ctx,
			`UPDATE articles SET deleted_at = clock_timestamp(), updated_at = clock_timestamp()
            WHERE id = $1`,
			id,
		)
		return err
	})
	if err != nil {
		return fmt.Errorf("delete article transaction: %w", classifyPostgresError(err))
	}
	return nil
}

func lockArticleActor(ctx context.Context, tx pgx.Tx, userID uint) (string, error) {
	var role string
	err := tx.QueryRow(
		ctx,
		`SELECT role FROM users WHERE id = $1 AND disabled_at IS NULL FOR SHARE`,
		userID,
	).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrUnauthorized
	}
	if err != nil {
		return "", fmt.Errorf("lock article actor: %w", err)
	}
	return role, nil
}

func lockArticle(ctx context.Context, tx pgx.Tx, id uint) (uint, *string, error) {
	var authorID uint
	var moderationStatus *string
	err := tx.QueryRow(
		ctx,
		`SELECT author_id, moderation_status FROM articles
        WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`,
		id,
	).Scan(
		&authorID,
		&moderationStatus,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil, domain.ErrNotFound
	}
	if err != nil {
		return 0, nil, fmt.Errorf("lock article: %w", err)
	}
	return authorID, moderationStatus, nil
}
