package postgres

import (
	"context"
	"fmt"
	"time"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *ConsultationOfferRepository) Create(ctx context.Context, input domain.ConsultationOffer) (*domain.ConsultationOfferResult, error) {
	var result domain.ConsultationOfferResult
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		peerID, err := findOfferChatParticipants(ctx, tx, input.ChatID, input.MentorID)
		if err != nil {
			return err
		}

		mentorRole, menteeRole, err := lockChatUserRoles(ctx, tx, input.MentorID, peerID)
		if err != nil {
			return err
		}
		if mentorRole == "" {
			return domain.ErrUnauthorized
		}
		if mentorRole != domain.MentorRole || menteeRole != domain.DefaultUserRole {
			return domain.ErrForbidden
		}

		profileExists, err := hasMentorProfile(ctx, tx, input.MentorID)
		if err != nil {
			return err
		}
		if !profileExists {
			return domain.ErrForbidden
		}

		_, err = lockAccessibleChat(ctx, tx, input.ChatID, input.MentorID)
		if err != nil {
			return err
		}

		var hasMessages bool
		err = tx.QueryRow(
			ctx,
			`SELECT EXISTS (SELECT 1 FROM chat_messages WHERE chat_id=$1)`,
			input.ChatID,
		).Scan(&hasMessages)
		if err != nil {
			return err
		}
		if !hasMessages {
			return domain.ErrInvalidState
		}

		result.Expired, err = expireChatOffers(ctx, tx, input.ChatID)
		if err != nil {
			return err
		}
		var pending bool
		err = tx.QueryRow(
			ctx,
			`SELECT EXISTS (SELECT 1 FROM consultation_offers WHERE chat_id=$1 AND status='pending')`,
			input.ChatID,
		).Scan(&pending)
		if err != nil {
			return err
		}
		if pending {
			result.Outcome = domain.OfferOutcomePendingExists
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
		if input.StartsAt != nil && !input.StartsAt.After(now) {
			return &domain.FieldError{Err: domain.ErrValidation, Fields: map[string]string{"starts_at": "must still be in the future"}}
		}

		input.MenteeID = peerID
		row, err := scanConsultationOffer(tx.QueryRow(
			ctx,
			`INSERT INTO consultation_offers
			(chat_id,mentor_id,mentee_id,title,description,starts_at,duration_minutes,price,
			consultation_type,sessions_count,created_at,expires_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,LEAST($11::timestamptz+INTERVAL '24 hours',$6::timestamptz))
			RETURNING id,chat_id,mentor_id,mentee_id,title,description,starts_at,duration_minutes,
			price,consultation_type,sessions_count,status,created_at,expires_at,decided_at`,
			input.ChatID,
			input.MentorID,
			input.MenteeID,
			input.Title,
			input.Description,
			input.StartsAt,
			input.DurationMinutes,
			input.Price,
			input.ConsultationType,
			input.SessionsCount,
			now,
		))
		if err != nil {
			return fmt.Errorf("insert consultation offer: %w", err)
		}

		result.Offer = consultationOfferToDomain(row)
		var message chatMessageRow
		err = tx.QueryRow(
			ctx,
			`INSERT INTO chat_messages (chat_id,sender_id,type,consultation_offer_id,created_at)
			VALUES ($1,$2,'consultation_proposal',$3,clock_timestamp())
			RETURNING id,chat_id,sender_id,type,text,client_message_id,created_at`,
			input.ChatID,
			input.MentorID,
			result.Offer.ID,
		).Scan(
			&message.ID,
			&message.ChatID,
			&message.SenderID,
			&message.Type,
			&message.Text,
			&message.ClientMessageID,
			&message.CreatedAt,
		)
		if err != nil {
			return fmt.Errorf("insert consultation offer card: %w", err)
		}

		result.Message = chatMessageToDomain(message)
		result.Message.Offer = result.Offer
		restored, err := restoreChat(ctx, tx, input.ChatID, peerID)
		if err != nil {
			return err
		}
		if restored {
			result.RestoredUserID = &peerID
		}
		return nil
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return &result, nil
}
