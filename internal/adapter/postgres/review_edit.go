package postgres

import (
	"context"
	"errors"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *ReviewRepository) Get(ctx context.Context, id uint) (*domain.Review, error) {
	return getReview(ctx, r.pool, id)
}

func (r *ReviewRepository) Update(ctx context.Context, userID, id uint, changes domain.ReviewChanges) (*domain.Review, error) {
	var item *domain.Review
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var authorID uint
		err := tx.QueryRow(
			ctx,
			`SELECT author_id FROM reviews
			WHERE id = $1 AND deleted_at IS NULL
			FOR NO KEY UPDATE`,
			id,
		).Scan(&authorID)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		err = domain.CheckOwner(userID, authorID)
		if err != nil {
			return err
		}

		_, err = tx.Exec(
			ctx,
			`UPDATE reviews SET rating = COALESCE($2, rating),
				text = CASE WHEN $3::boolean THEN $4 ELSE text END
			WHERE id = $1`,
			id,
			changes.Rating,
			changes.TextProvided,
			changes.Text,
		)
		if err != nil {
			return err
		}
		item, err = getReview(ctx, tx, id)
		return err
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return item, nil
}

func markReviewDeleted(ctx context.Context, tx pgx.Tx, id uint) error {
	_, err := tx.Exec(
		ctx,
		`UPDATE reviews SET deleted_at = clock_timestamp()
		WHERE id = $1 AND deleted_at IS NULL`,
		id,
	)
	return err
}

func getReview(ctx context.Context, db interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, id uint) (*domain.Review, error) {
	var row reviewRow
	err := db.QueryRow(
		ctx,
		`SELECT r.id, r.consultation_id, r.mentor_id, u.id, u.name, u.last_name,
			u.avatar_key, u.disabled_at, r.rating, r.text, r.created_at
		FROM reviews r
		JOIN users u ON u.id = r.author_id
		WHERE r.id = $1 AND r.deleted_at IS NULL`,
		id,
	).Scan(
		&row.ID,
		&row.ConsultationID,
		&row.MentorID,
		&row.AuthorID,
		&row.AuthorName,
		&row.AuthorLastName,
		&row.AuthorAvatarKey,
		&row.AuthorDisabledAt,
		&row.Rating,
		&row.Text,
		&row.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	item := reviewToDomain(row)
	return &item, nil
}
