package postgres

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *ConsultationOfferRepository) Accept(ctx context.Context, id, userID uint) (*domain.ConsultationOfferResult, error) {
	return r.decide(ctx, id, userID, true)
}

func (r *ConsultationOfferRepository) Reject(ctx context.Context, id, userID uint) (*domain.ConsultationOfferResult, error) {
	return r.decide(ctx, id, userID, false)
}

func (r *ConsultationOfferRepository) decide(ctx context.Context, id, userID uint, accept bool) (*domain.ConsultationOfferResult, error) {
	var result domain.ConsultationOfferResult
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var chatID, mentorID, menteeID uint
		err := tx.QueryRow(
			ctx,
			`SELECT chat_id,mentor_id,mentee_id FROM consultation_offers WHERE id=$1`,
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

		err = domain.CheckOwner(userID, menteeID)
		if err != nil {
			return err
		}

		actorRole, mentorRole, err := lockChatUserRoles(ctx, tx, userID, mentorID)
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

		offer, err := lockConsultationOffer(ctx, tx, id)
		if err != nil {
			return err
		}

		result.Offer = offer
		if offer.Status != domain.ConsultationOfferPending {
			if accept && offer.Status != domain.ConsultationOfferAccepted || !accept && offer.Status != domain.ConsultationOfferRejected {
				result.Outcome = domain.OfferOutcomeInvalidState
			}
			return nil
		}

		expired, err := expireChatOffers(ctx, tx, chatID)
		if err != nil {
			return err
		}
		if len(expired) > 0 {
			result.Offer = &expired[0]
			result.Updated = true
			if accept {
				result.Outcome = domain.OfferOutcomeInvalidState
			}
			return nil
		}
		if !accept {
			row, err := scanConsultationOffer(tx.QueryRow(
				ctx,
				`UPDATE consultation_offers SET status='rejected',decided_at=LEAST(clock_timestamp(),expires_at)
				WHERE id=$1
				RETURNING id,chat_id,mentor_id,mentee_id,title,description,starts_at,duration_minutes,
				price,consultation_type,sessions_count,status,created_at,expires_at,decided_at`,
				id,
			))
			if err != nil {
				return err
			}
			result.Offer = consultationOfferToDomain(row)
			result.Updated = true
			return nil
		}

		profileExists, err := hasMentorProfile(ctx, tx, mentorID)
		if err != nil {
			return err
		}
		if mentorRole != domain.MentorRole || !profileExists {
			result.Outcome = domain.OfferOutcomeUnavailable
			return nil
		}

		row, err := scanConsultationOffer(tx.QueryRow(
			ctx,
			`WITH decision AS MATERIALIZED (SELECT clock_timestamp() AS now)
			UPDATE consultation_offers SET status='accepted',decided_at=decision.now
			FROM decision WHERE id=$1 AND expires_at>decision.now
			RETURNING id,chat_id,mentor_id,mentee_id,title,description,starts_at,duration_minutes,
			price,consultation_type,sessions_count,status,created_at,expires_at,decided_at`,
			id,
		))
		if errors.Is(err, pgx.ErrNoRows) {
			expired, err = expireChatOffers(ctx, tx, chatID)
			if err != nil {
				return err
			}
			if len(expired) > 0 {
				result.Offer = &expired[0]
				result.Updated = true
			}
			result.Outcome = domain.OfferOutcomeInvalidState
			return nil
		}
		if err != nil {
			return err
		}

		result.Offer = consultationOfferToDomain(row)
		_, err = tx.Exec(
			ctx,
			`INSERT INTO consultations (offer_id,chat_id) VALUES ($1,$2)`,
			id,
			chatID,
		)
		if err != nil {
			return fmt.Errorf("create accepted consultation: %w", err)
		}
		result.Updated = true
		return nil
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return &result, nil
}
