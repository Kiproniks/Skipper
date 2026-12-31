package postgres

import (
	"context"
	"errors"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *ConsultationRepository) Cancel(ctx context.Context, id, userID uint, reason string) (*domain.Consultation, error) {
	var item *domain.Consultation
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var chatID, mentorID, menteeID uint
		err := tx.QueryRow(
			ctx,
			`SELECT c.chat_id,o.mentor_id,o.mentee_id
			FROM consultations c JOIN consultation_offers o ON o.id=c.offer_id WHERE c.id=$1`,
			id,
		).Scan(
			&chatID,
			&mentorID,
			&menteeID,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		if userID != mentorID {
			err = domain.CheckOwner(userID, menteeID)
			if err != nil {
				return err
			}
		}

		recipientID := mentorID
		if userID == mentorID {
			recipientID = menteeID
		}
		actorRole, _, err := lockChatUserRoles(ctx, tx, userID, recipientID)
		if err != nil {
			return err
		}
		if actorRole == "" {
			return domain.ErrUnauthorized
		}
		_, err = lockAccessibleChat(ctx, tx, chatID, userID)
		if err != nil {
			return err
		}
		item, err = lockConsultation(ctx, tx, id)
		if err != nil {
			return err
		}
		if item.Status == domain.ConsultationCancelled {
			if item.CancellationReason != nil && *item.CancellationReason == reason {
				return nil
			}
			return domain.ErrInvalidState
		}
		if item.Status != domain.ConsultationScheduled {
			return domain.ErrInvalidState
		}

		err = tx.QueryRow(
			ctx,
			`WITH decision AS MATERIALIZED (SELECT clock_timestamp() AS now)
			UPDATE consultations SET status='cancelled',cancellation_reason=$2
			FROM decision WHERE id=$1 AND status='scheduled'
			AND ($4<>'single' OR $3::timestamptz IS NULL OR decision.now<$3::timestamptz-INTERVAL '24 hours')
			RETURNING status,cancellation_reason`,
			id,
			reason,
			item.Offer.StartsAt,
			item.Offer.ConsultationType,
		).Scan(
			&item.Status,
			&item.CancellationReason,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrCancellationDeadlinePassed
		}
		return err
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return item, nil
}
