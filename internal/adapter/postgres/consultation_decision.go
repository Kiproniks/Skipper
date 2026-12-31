package postgres

import (
	"context"
	"errors"
	"time"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *ConsultationRepository) Conduct(ctx context.Context, id, userID uint) (*domain.Consultation, error) {
	return r.changeCompletion(ctx, id, userID, true)
}

func (r *ConsultationRepository) Confirm(ctx context.Context, id, userID uint) (*domain.Consultation, error) {
	return r.changeCompletion(ctx, id, userID, false)
}

func (r *ConsultationRepository) changeCompletion(ctx context.Context, id, userID uint, conduct bool) (*domain.Consultation, error) {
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

		ownerID, recipientID := menteeID, mentorID
		if conduct {
			ownerID, recipientID = mentorID, menteeID
		}
		err = domain.CheckOwner(userID, ownerID)
		if err != nil {
			return err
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
		if conduct && item.Offer.ConsultationType == domain.ConsultationTypeSeries {
			return domain.ErrInvalidState
		}

		if item.Status == domain.ConsultationCompleted {
			if conduct && item.AwaitingSince == nil {
				return domain.ErrInvalidState
			}
			return nil
		}
		if item.Status == domain.ConsultationAwaitingConfirmation && item.AwaitingSince != nil {
			if conduct {
				return nil
			}
			return tx.QueryRow(
				ctx,
				`WITH decision AS MATERIALIZED (SELECT clock_timestamp() AS now)
				UPDATE consultations SET status='completed',
				completed_at=LEAST(decision.now,awaiting_since+INTERVAL '24 hours')
				FROM decision WHERE id=$1 AND status='awaiting_confirmation'
				RETURNING status,awaiting_since,completed_at`,
				id,
			).Scan(
				&item.Status,
				&item.AwaitingSince,
				&item.CompletedAt,
			)
		}
		if !conduct || item.Status != domain.ConsultationScheduled {
			return domain.ErrInvalidState
		}

		var endsAt *time.Time
		if item.Offer.ConsultationType == domain.ConsultationTypeSingle && item.Offer.StartsAt != nil && item.Offer.DurationMinutes != nil {
			value := item.Offer.StartsAt.Add(time.Duration(*item.Offer.DurationMinutes) * time.Minute)
			endsAt = &value
		}
		err = tx.QueryRow(
			ctx,
			`WITH decision AS MATERIALIZED (SELECT clock_timestamp() AS now)
			UPDATE consultations SET status='awaiting_confirmation',awaiting_since=decision.now,completed_at=NULL
			FROM decision WHERE id=$1 AND status='scheduled' AND ($2::timestamptz IS NULL OR decision.now>=$2::timestamptz)
			RETURNING status,awaiting_since,completed_at`,
			id,
			endsAt,
		).Scan(
			&item.Status,
			&item.AwaitingSince,
			&item.CompletedAt,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrConsultationNotFinished
		}
		if err != nil {
			return err
		}
		return r.completion.ScheduleCompletion(ctx, tx, item.ID, *item.AwaitingSince)
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return item, nil
}

func lockConsultation(ctx context.Context, tx pgx.Tx, id uint) (*domain.Consultation, error) {
	row, err := scanConsultation(tx.QueryRow(
		ctx,
		`SELECT c.id,c.status,c.completed_sessions_count,c.created_at,c.awaiting_since,c.completed_at,c.cancellation_reason,c.dispute_reason,
		o.id,o.chat_id,o.mentor_id,o.mentee_id,o.title,o.description,o.starts_at,
		o.duration_minutes,o.price,o.consultation_type,o.sessions_count,o.status,o.created_at,o.expires_at,o.decided_at
		FROM consultations c
		JOIN consultation_offers o ON o.id=c.offer_id
		WHERE c.id=$1
		FOR UPDATE OF c`,
		id,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	items := []domain.Consultation{consultationToDomain(row)}
	err = loadConsultationDisputes(ctx, tx, items)
	if err != nil {
		return nil, err
	}
	return &items[0], nil
}
