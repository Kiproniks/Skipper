package postgres

import (
	"context"
	"errors"
	"time"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func expireChatOffers(ctx context.Context, tx pgx.Tx, chatID uint) ([]domain.ConsultationOffer, error) {
	rows, err := tx.Query(
		ctx,
		`UPDATE consultation_offers SET status='rejected',decided_at=expires_at
		WHERE chat_id=$1 AND status='pending' AND expires_at<=clock_timestamp()
		RETURNING id,chat_id,mentor_id,mentee_id,title,description,starts_at,duration_minutes,
		price,consultation_type,sessions_count,status,created_at,expires_at,decided_at`,
		chatID,
	)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var expired []domain.ConsultationOffer
	for rows.Next() {
		row, err := scanConsultationOffer(rows)
		if err != nil {
			return nil, err
		}
		expired = append(expired, *consultationOfferToDomain(row))
	}

	return expired, rows.Err()
}

func (r *ConsultationOfferRepository) Expire(ctx context.Context, limit int) ([]domain.ConsultationOffer, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT chat_id FROM consultation_offers
		WHERE status='pending' AND expires_at<=clock_timestamp()
		ORDER BY expires_at,id LIMIT $1`,
		limit,
	)
	if err != nil {
		return nil, classifyPostgresError(err)
	}

	chatIDs, err := pgx.CollectRows(rows, pgx.RowTo[uint])
	if err != nil {
		return nil, classifyPostgresError(err)
	}

	var expired []domain.ConsultationOffer
	for _, chatID := range chatIDs {
		var changed []domain.ConsultationOffer
		err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
			var lockedID uint
			err := tx.QueryRow(
				ctx,
				`SELECT id FROM chats WHERE id=$1 FOR UPDATE SKIP LOCKED`,
				chatID,
			).Scan(&lockedID)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			changed, err = expireChatOffers(ctx, tx, lockedID)
			return err
		})
		if err != nil {
			return expired, classifyPostgresError(err)
		}
		expired = append(expired, changed...)
	}

	return expired, nil
}

func (r *ConsultationOfferRepository) NextExpiration(ctx context.Context) (*time.Time, error) {
	var next *time.Time
	err := r.pool.QueryRow(
		ctx,
		`SELECT min(expires_at) FROM consultation_offers WHERE status='pending'`,
	).Scan(&next)
	if err != nil {
		return nil, classifyPostgresError(err)
	}

	return next, nil
}
