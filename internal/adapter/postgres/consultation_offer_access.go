package postgres

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func findOfferChatParticipants(ctx context.Context, tx pgx.Tx, chatID, userID uint) (uint, error) {
	var peerID uint
	err := tx.QueryRow(
		ctx,
		`SELECT CASE WHEN initiator_id=$2 THEN recipient_id ELSE initiator_id END
		FROM chats WHERE id=$1 AND $2 IN (initiator_id,recipient_id)`,
		chatID,
		userID,
	).Scan(&peerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, domain.ErrChatNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("find offer chat participants: %w", err)
	}
	return peerID, nil
}

func hasMentorProfile(ctx context.Context, tx pgx.Tx, userID uint) (bool, error) {
	var exists bool
	err := tx.QueryRow(
		ctx,
		`SELECT EXISTS (SELECT 1 FROM mentor_profiles WHERE user_id=$1)`,
		userID,
	).Scan(&exists)
	return exists, err
}

func lockConsultationOffer(ctx context.Context, tx pgx.Tx, id uint) (*domain.ConsultationOffer, error) {
	row, err := scanConsultationOffer(tx.QueryRow(
		ctx,
		`SELECT id,chat_id,mentor_id,mentee_id,title,description,starts_at,duration_minutes,
		price,consultation_type,sessions_count,status,created_at,expires_at,decided_at
		FROM consultation_offers WHERE id=$1 FOR UPDATE`,
		id,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return consultationOfferToDomain(row), nil
}
