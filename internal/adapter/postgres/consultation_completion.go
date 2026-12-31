package postgres

import (
	"context"
	"errors"
	"time"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *ConsultationRepository) CompleteIfDue(ctx context.Context, id uint, awaitingSince time.Time) (*time.Time, error) {
	var next *time.Time
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var chatID uint
		err := tx.QueryRow(
			ctx,
			`SELECT chat_id FROM consultations WHERE id=$1`,
			id,
		).Scan(&chatID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		err = tx.QueryRow(
			ctx,
			`SELECT id FROM chats WHERE id=$1 FOR UPDATE`,
			chatID,
		).Scan(&chatID)
		if err != nil {
			return err
		}

		var status string
		var currentAwaitingSince *time.Time
		err = tx.QueryRow(
			ctx,
			`SELECT status,awaiting_since FROM consultations WHERE id=$1 FOR UPDATE`,
			id,
		).Scan(
			&status,
			&currentAwaitingSince,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if status != domain.ConsultationAwaitingConfirmation || currentAwaitingSince == nil || !currentAwaitingSince.Equal(awaitingSince) {
			return nil
		}

		var now time.Time
		err = tx.QueryRow(
			ctx,
			`SELECT clock_timestamp()`,
		).Scan(&now)
		if err != nil {
			return err
		}
		deadline := currentAwaitingSince.Add(24 * time.Hour)
		if now.Before(deadline) {
			next = &deadline
			return nil
		}
		_, err = tx.Exec(
			ctx,
			`UPDATE consultations SET status='completed',completed_at=awaiting_since+INTERVAL '24 hours'
            WHERE id=$1 AND status='awaiting_confirmation' AND awaiting_since=$2`,
			id,
			awaitingSince,
		)
		return err
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return next, nil
}
