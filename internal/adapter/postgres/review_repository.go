package postgres

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const reviewJSON = `jsonb_build_object(
    'ID', r.id, 'ConsultationID', r.consultation_id, 'MentorID', r.mentor_id,
    'AuthorID', u.id, 'AuthorName', u.name, 'AuthorLastName', u.last_name,
    'AuthorAvatarKey', u.avatar_key, 'AuthorDisabledAt', u.disabled_at,
    'Rating', r.rating, 'Text', r.text, 'CreatedAt', r.created_at)`

type ReviewRepository struct {
	pool *pgxpool.Pool
}

func NewReviewRepository(pool *pgxpool.Pool) *ReviewRepository {
	return &ReviewRepository{pool: pool}
}

func (r *ReviewRepository) Create(ctx context.Context, review domain.Review) (*domain.Review, error) {
	var item domain.Review
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var authorID uint
		err := tx.QueryRow(
			ctx,
			`SELECT id 
			FROM users 
			WHERE id = $1 AND disabled_at IS NULL 
			FOR SHARE`,
			review.Author.ID,
		).Scan(&authorID)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrUnauthorized
		}
		if err != nil {
			return fmt.Errorf("lock review author: %w", err)
		}

		var menteeID, mentorID uint
		var status string
		err = tx.QueryRow(
			ctx,
			`SELECT o.mentee_id, o.mentor_id, c.status
            FROM consultations c 
			JOIN consultation_offers o 
			ON o.id = c.offer_id
            WHERE c.id = $1 FOR SHARE OF c, o`,
			review.ConsultationID,
		).Scan(
			&menteeID,
			&mentorID,
			&status,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock reviewed consultation: %w", err)
		}

		err = domain.CheckOwner(review.Author.ID, menteeID)
		if err != nil {
			return err
		}
		if status != domain.ConsultationCompleted {
			return domain.ErrConsultationNotCompleted
		}

		var id uint
		err = tx.QueryRow(
			ctx,
			`INSERT INTO reviews (consultation_id, author_id, mentor_id, rating, text)
            VALUES ($1, $2, $3, $4, $5)
            ON CONFLICT (consultation_id) WHERE deleted_at IS NULL DO NOTHING
            RETURNING id`,
			review.ConsultationID,
			review.Author.ID,
			mentorID,
			review.Rating,
			review.Text,
		).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrReviewConflict
		}
		if err != nil {
			return fmt.Errorf("insert review: %w", err)
		}

		created, err := getReview(ctx, tx, id)
		if err != nil {
			return fmt.Errorf("read created review: %w", err)
		}
		item = *created
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("create review transaction: %w", classifyPostgresError(err))
	}
	return &item, nil
}
