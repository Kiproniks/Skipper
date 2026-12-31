package postgres

import (
	"context"
	"errors"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *ConsultationRepository) Progress(ctx context.Context, id, userID uint, completedSessionsCount int32) (*domain.Consultation, error) {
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
		err = domain.CheckOwner(userID, mentorID)
		if err != nil {
			return err
		}

		actorRole, _, err := lockChatUserRoles(ctx, tx, userID, menteeID)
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

		if item.Offer.ConsultationType != domain.ConsultationTypeSeries {
			return domain.ErrInvalidState
		}
		if item.Status != domain.ConsultationScheduled && item.Status != domain.ConsultationAwaitingConfirmation {
			return domain.ErrInvalidState
		}
		if completedSessionsCount > *item.Offer.SessionsCount {
			return &domain.FieldError{Err: domain.ErrValidation, Fields: map[string]string{"completed_sessions_count": "must not exceed sessions_count"}}
		}

		previousStatus := item.Status
		err = tx.QueryRow(
			ctx,
			`WITH decision AS MATERIALIZED (SELECT clock_timestamp() AS now)
			UPDATE consultations SET completed_sessions_count=$2::integer,
			status=CASE WHEN $2::integer=$3::integer THEN 'awaiting_confirmation' ELSE 'scheduled' END,
			awaiting_since=CASE WHEN $2::integer=$3::integer THEN COALESCE(awaiting_since,decision.now) ELSE NULL END,
			completed_at=NULL
			FROM decision WHERE id=$1
			AND (status='scheduled' OR (status='awaiting_confirmation' AND decision.now<awaiting_since+INTERVAL '24 hours'))
			RETURNING status,completed_sessions_count,awaiting_since,completed_at`,
			id,
			completedSessionsCount,
			item.Offer.SessionsCount,
		).Scan(
			&item.Status,
			&item.CompletedSessionsCount,
			&item.AwaitingSince,
			&item.CompletedAt,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrInvalidState
		}
		if err != nil {
			return err
		}
		if previousStatus != domain.ConsultationAwaitingConfirmation && item.Status == domain.ConsultationAwaitingConfirmation {
			return r.completion.ScheduleCompletion(ctx, tx, item.ID, *item.AwaitingSince)
		}
		return nil
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return item, nil
}
