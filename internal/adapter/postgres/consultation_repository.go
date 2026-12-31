package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ConsultationCompletionScheduler interface {
	ScheduleCompletion(ctx context.Context, tx pgx.Tx, id uint, awaitingSince time.Time) error
}

type ConsultationRepository struct {
	pool       *pgxpool.Pool
	completion ConsultationCompletionScheduler
}

func NewConsultationRepository(pool *pgxpool.Pool, completion ConsultationCompletionScheduler) *ConsultationRepository {
	return &ConsultationRepository{
		pool:       pool,
		completion: completion,
	}
}

func (r *ConsultationRepository) List(ctx context.Context, userID uint) ([]domain.Consultation, error) {
	var items []domain.Consultation
	err := pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	}, func(tx pgx.Tx) error {
		rows, err := tx.Query(
			ctx,
			`SELECT c.id,c.status,c.completed_sessions_count,c.created_at,
		c.awaiting_since,c.completed_at,c.cancellation_reason,c.dispute_reason,
		o.id,o.chat_id,o.mentor_id,o.mentee_id,o.title,o.description,o.starts_at,
		o.duration_minutes,o.price,o.consultation_type,o.sessions_count,o.status,o.created_at,o.expires_at,o.decided_at
		FROM consultations c
		JOIN consultation_offers o ON o.id=c.offer_id
		JOIN users viewer ON viewer.id=$1 AND viewer.disabled_at IS NULL
		WHERE $1 IN (o.mentor_id,o.mentee_id)
		ORDER BY c.created_at DESC,c.id DESC`,
			userID,
		)
		if err != nil {
			return fmt.Errorf("query consultations: %w", classifyPostgresError(err))
		}
		defer rows.Close()

		items = make([]domain.Consultation, 0)
		for rows.Next() {
			row, err := scanConsultation(rows)
			if err != nil {
				return fmt.Errorf("scan consultations: %w", classifyPostgresError(err))
			}
			items = append(items, consultationToDomain(row))
		}

		err = rows.Err()
		if err != nil {
			return fmt.Errorf("read consultations: %w", classifyPostgresError(err))
		}

		rows.Close()
		err = loadConsultationDisputes(ctx, tx, items)
		if err != nil {
			return classifyPostgresError(err)
		}
		return nil
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return items, nil
}

func (r *ConsultationRepository) Get(ctx context.Context, id, userID uint) (*domain.Consultation, error) {
	var items []domain.Consultation
	err := pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	}, func(tx pgx.Tx) error {
		row, err := scanConsultation(tx.QueryRow(
			ctx,
			`SELECT c.id,c.status,c.completed_sessions_count,c.created_at,
		c.awaiting_since,c.completed_at,c.cancellation_reason,c.dispute_reason,
		o.id,o.chat_id,o.mentor_id,o.mentee_id,o.title,o.description,o.starts_at,
		o.duration_minutes,o.price,o.consultation_type,o.sessions_count,o.status,o.created_at,o.expires_at,o.decided_at
		FROM consultations c
		JOIN consultation_offers o ON o.id=c.offer_id
		JOIN users viewer ON viewer.id=$2 AND viewer.disabled_at IS NULL
		WHERE c.id=$1`,
			id,
			userID,
		))
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("query consultation: %w", classifyPostgresError(err))
		}
		items = []domain.Consultation{consultationToDomain(row)}
		err = loadConsultationDisputes(ctx, tx, items)
		if err != nil {
			return classifyPostgresError(err)
		}
		return nil
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return &items[0], nil
}

func scanConsultation(row pgx.Row) (consultationRow, error) {
	var item consultationRow
	err := row.Scan(
		&item.ID,
		&item.Status,
		&item.CompletedSessionsCount,
		&item.CreatedAt,
		&item.AwaitingSince,
		&item.CompletedAt,
		&item.CancellationReason,
		&item.DisputeReason,
		&item.Offer.ID,
		&item.Offer.ChatID,
		&item.Offer.MentorID,
		&item.Offer.MenteeID,
		&item.Offer.Title,
		&item.Offer.Description,
		&item.Offer.StartsAt,
		&item.Offer.DurationMinutes,
		&item.Offer.Price,
		&item.Offer.ConsultationType,
		&item.Offer.SessionsCount,
		&item.Offer.Status,
		&item.Offer.CreatedAt,
		&item.Offer.ExpiresAt,
		&item.Offer.DecidedAt,
	)
	return item, err
}
