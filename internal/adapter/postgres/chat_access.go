package postgres

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func lockAccessibleChat(ctx context.Context, tx pgx.Tx, chatID, userID uint) (*chatAccessRow, error) {
	var activeUserID uint
	err := tx.QueryRow(
		ctx,
		`SELECT id FROM users
		WHERE id = $1 AND disabled_at IS NULL
		FOR SHARE`,
		userID,
	).Scan(&activeUserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrChatNotFound
	}
	if err != nil {
		return nil, err
	}
	var kind string
	err = tx.QueryRow(
		ctx,
		`SELECT kind FROM chats
		WHERE id = $1`,
		chatID,
	).Scan(&kind)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrChatNotFound
	}
	if err != nil {
		return nil, err
	}
	if kind == domain.ChatDispute {
		return lockDisputeChat(ctx, tx, chatID, userID)
	}
	var row chatAccessRow
	err = tx.QueryRow(
		ctx,
		`SELECT initiator_id, recipient_id, recipient_opened_at
		FROM chats
		WHERE id = $1 AND kind = 'direct' AND $2 IN (initiator_id, recipient_id)
		FOR UPDATE`,
		chatID,
		userID,
	).Scan(
		&row.InitiatorID,
		&row.RecipientID,
		&row.RecipientOpenedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrChatNotFound
	}
	if err != nil {
		return nil, err
	}
	if userID == row.RecipientID && row.RecipientOpenedAt == nil {
		var hasMessages bool
		err = tx.QueryRow(
			ctx,
			`SELECT EXISTS (
				SELECT 1 FROM chat_messages
				WHERE chat_id = $1
			)`,
			chatID,
		).Scan(&hasMessages)
		if err != nil {
			return nil, err
		}
		if !hasMessages {
			return nil, domain.ErrChatNotFound
		}
	}
	row.Kind = domain.ChatDirect
	row.ParticipantIDs = []uint{row.InitiatorID, row.RecipientID}
	peerID := row.RecipientID
	if userID == row.RecipientID {
		peerID = row.InitiatorID
	}
	row.PeerID = &peerID
	return &row, nil
}

func lockDisputeChat(ctx context.Context, tx pgx.Tx, chatID, userID uint) (*chatAccessRow, error) {
	var participantID uint
	var adminID *uint
	var status string
	err := tx.QueryRow(
		ctx,
		`SELECT dc.participant_id, d.admin_id, d.status
		FROM dispute_chats dc
		JOIN disputes d ON d.id = dc.dispute_id
		WHERE dc.chat_id = $1
		FOR UPDATE OF d`,
		chatID,
	).Scan(
		&participantID,
		&adminID,
		&status,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrChatNotFound
	}
	if err != nil {
		return nil, err
	}
	if userID != participantID && (adminID == nil || *adminID != userID) {
		return nil, domain.ErrChatNotFound
	}
	var id uint
	err = tx.QueryRow(
		ctx,
		`SELECT id FROM chats
		WHERE id = $1
		FOR UPDATE`,
		chatID,
	).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("lock dispute chat: %w", err)
	}
	row := chatAccessRow{
		Kind:           domain.ChatDispute,
		DisputeStatus:  status,
		ParticipantIDs: []uint{participantID},
	}
	if adminID != nil {
		row.ParticipantIDs = append(row.ParticipantIDs, *adminID)
	}
	if userID == participantID {
		row.PeerID = adminID
	} else {
		row.PeerID = &participantID
	}
	return &row, nil
}
