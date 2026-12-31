package postgres

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ConsultationOfferRepository struct{ pool *pgxpool.Pool }

func NewConsultationOfferRepository(pool *pgxpool.Pool) *ConsultationOfferRepository {
	return &ConsultationOfferRepository{pool: pool}
}

func (r *ConsultationOfferRepository) List(ctx context.Context, userID uint) ([]domain.ConsultationOffer, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT o.id,o.chat_id,o.mentor_id,o.mentee_id,o.title,o.description,o.starts_at,
		o.duration_minutes,o.price,o.consultation_type,o.sessions_count,
		CASE WHEN o.status='pending' AND o.expires_at<=statement_timestamp() THEN 'rejected' ELSE o.status END,
		o.created_at,o.expires_at,
		CASE WHEN o.status='pending' AND o.expires_at<=statement_timestamp() THEN o.expires_at ELSE o.decided_at END
		FROM consultation_offers o
		JOIN users viewer ON viewer.id=$1 AND viewer.disabled_at IS NULL
		WHERE $1 IN (o.mentor_id,o.mentee_id)
		ORDER BY o.created_at DESC,o.id DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("query consultation offers: %w", classifyPostgresError(err))
	}

	defer rows.Close()

	items := make([]domain.ConsultationOffer, 0)
	for rows.Next() {
		row, err := scanConsultationOffer(rows)
		if err != nil {
			return nil, fmt.Errorf("scan consultation offers: %w", classifyPostgresError(err))
		}
		items = append(items, *consultationOfferToDomain(row))
	}

	err = rows.Err()
	if err != nil {
		return nil, classifyPostgresError(err)
	}

	return items, nil
}

func (r *ConsultationOfferRepository) Get(ctx context.Context, id, userID uint) (*domain.ConsultationOffer, error) {
	row, err := scanConsultationOffer(r.pool.QueryRow(
		ctx,
		`SELECT o.id,o.chat_id,o.mentor_id,o.mentee_id,o.title,o.description,o.starts_at,
		o.duration_minutes,o.price,o.consultation_type,o.sessions_count,
		CASE WHEN o.status='pending' AND o.expires_at<=statement_timestamp() THEN 'rejected' ELSE o.status END,
		o.created_at,o.expires_at,
		CASE WHEN o.status='pending' AND o.expires_at<=statement_timestamp() THEN o.expires_at ELSE o.decided_at END
		FROM consultation_offers o
		JOIN users viewer ON viewer.id=$2 AND viewer.disabled_at IS NULL
		WHERE o.id=$1`,
		id,
		userID,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, classifyPostgresError(err)
	}

	return consultationOfferToDomain(row), nil
}

func scanConsultationOffer(row pgx.Row) (consultationOfferRow, error) {
	var offer consultationOfferRow
	err := row.Scan(
		&offer.ID,
		&offer.ChatID,
		&offer.MentorID,
		&offer.MenteeID,
		&offer.Title,
		&offer.Description,
		&offer.StartsAt,
		&offer.DurationMinutes,
		&offer.Price,
		&offer.ConsultationType,
		&offer.SessionsCount,
		&offer.Status,
		&offer.CreatedAt,
		&offer.ExpiresAt,
		&offer.DecidedAt,
	)
	return offer, err
}
