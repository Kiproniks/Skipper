package postgres

import (
	"context"
	"errors"
	"time"

	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/dispute"

	"github.com/jackc/pgx/v5"
)

func (r *DisputeRepository) OpenConsultation(ctx context.Context, userID, id uint, input dispute.OpenInput) (*domain.DisputeMutation, error) {
	var result domain.DisputeMutation
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := lockDisputeActor(ctx, tx, userID)
		if err != nil {
			return err
		}
		item, err := lockDisputeConsultation(ctx, tx, id)
		if err != nil {
			return err
		}
		if userID != item.Offer.MentorID && userID != item.Offer.MenteeID {
			return domain.ErrNotFound
		}
		existing, err := lockTargetDispute(ctx, tx, &id, nil)
		if err != nil {
			return err
		}
		if existing != nil {
			err = domain.CheckDisputeRepeat(*existing, userID, input.Reason, input.Comment)
			if err != nil {
				return err
			}
			result.Dispute = *existing
			item.Dispute = existing
			result.Consultation = item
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
		err = domain.CheckDisputeOpen(*item, userID, now)
		if err != nil {
			return err
		}
		created, err := insertDispute(ctx, tx, domain.Dispute{
			ConsultationID: &id,
			MentorID:       item.Offer.MentorID,
			MenteeID:       &item.Offer.MenteeID,
			OpenedBy:       userID,
			Reason:         input.Reason,
			Comment:        input.Comment,
		})
		if err != nil {
			return err
		}
		_, err = tx.Exec(
			ctx,
			`UPDATE consultations SET status='disputed' WHERE id=$1`,
			id,
		)
		if err != nil {
			return err
		}
		item.Status = domain.ConsultationDisputed
		item.Dispute = created
		result.Dispute = *created
		result.Consultation = item
		result.Changed = true
		return nil
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return &result, nil
}

func (r *DisputeRepository) OpenReview(ctx context.Context, userID, id uint, input dispute.OpenInput) (*domain.DisputeMutation, error) {
	var result domain.DisputeMutation
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := lockDisputeActor(ctx, tx, userID)
		if err != nil {
			return err
		}
		var mentorID uint
		var deleted bool
		err = tx.QueryRow(
			ctx,
			`SELECT mentor_id, deleted_at IS NOT NULL FROM reviews
			WHERE id = $1 FOR UPDATE`,
			id,
		).Scan(
			&mentorID,
			&deleted,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		err = domain.CheckOwner(userID, mentorID)
		if err != nil {
			return domain.ErrNotFound
		}
		existing, err := lockTargetDispute(ctx, tx, nil, &id)
		if err != nil {
			return err
		}
		if existing != nil {
			err = domain.CheckDisputeRepeat(*existing, userID, input.Reason, input.Comment)
			if err != nil {
				return err
			}
			result.Dispute = *existing
			return nil
		}
		if deleted {
			return domain.ErrNotFound
		}
		created, err := insertDispute(ctx, tx, domain.Dispute{
			ReviewID: &id,
			MentorID: mentorID,
			OpenedBy: userID,
			Reason:   input.Reason,
			Comment:  input.Comment,
		})
		if err != nil {
			return err
		}
		result.Dispute = *created
		result.Changed = true
		return nil
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return &result, nil
}

func insertDispute(ctx context.Context, tx pgx.Tx, item domain.Dispute) (*domain.Dispute, error) {
	var id uint
	err := tx.QueryRow(
		ctx,
		`INSERT INTO disputes(consultation_id,review_id,mentor_id,mentee_id,opened_by,reason,comment)
		VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
		item.ConsultationID,
		item.ReviewID,
		item.MentorID,
		item.MenteeID,
		item.OpenedBy,
		item.Reason,
		item.Comment,
	).Scan(&id)
	if err != nil {
		return nil, err
	}
	parties := []struct {
		name string
		id   uint
	}{
		{
			name: "mentor",
			id:   item.MentorID,
		},
	}
	if item.MenteeID != nil {
		parties = append(parties, struct {
			name string
			id   uint
		}{
			name: "mentee",
			id:   *item.MenteeID,
		})
	}
	for _, party := range parties {
		var chatID uint
		err = tx.QueryRow(
			ctx,
			`INSERT INTO chats(kind) VALUES('dispute') RETURNING id`,
		).Scan(&chatID)
		if err != nil {
			return nil, err
		}
		_, err = tx.Exec(
			ctx,
			`INSERT INTO dispute_chats(chat_id,dispute_id,party,participant_id) VALUES($1,$2,$3,$4)`,
			chatID,
			id,
			party.name,
			party.id,
		)
		if err != nil {
			return nil, err
		}
	}
	return readDispute(ctx, tx, id)
}

func lockDisputeConsultation(ctx context.Context, tx pgx.Tx, id uint) (*domain.Consultation, error) {
	var chatID uint
	err := tx.QueryRow(
		ctx,
		`SELECT chat_id FROM consultations WHERE id=$1`,
		id,
	).Scan(&chatID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	err = tx.QueryRow(
		ctx,
		`SELECT id FROM chats WHERE id=$1 FOR UPDATE`,
		chatID,
	).Scan(&chatID)
	if err != nil {
		return nil, err
	}
	return lockConsultation(ctx, tx, id)
}
