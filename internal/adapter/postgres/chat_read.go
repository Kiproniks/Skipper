package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *ChatRepository) MarkRead(ctx context.Context, inputState domain.ChatReadState) (*domain.ChatReadResult, error) {
	input := chatReadStateToRow(inputState)
	var output domain.ChatReadResult
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		access, err := lockAccessibleChat(ctx, tx, input.ChatID, input.ReaderID)
		if err != nil {
			return err
		}

		output.ParticipantIDs = access.ParticipantIDs

		var messageCreatedAt time.Time
		err = tx.QueryRow(
			ctx,
			`SELECT created_at FROM chat_messages
			WHERE chat_id = $1 AND id = $2`,
			input.ChatID,
			input.LastReadMessageID,
		).Scan(&messageCreatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return &domain.FieldError{
				Err:    domain.ErrValidation,
				Fields: map[string]string{"last_read_message_id": "Message does not exist in this chat."},
			}
		}
		if err != nil {
			return fmt.Errorf("read chat read target: %w", err)
		}

		result, err := tx.Exec(
			ctx,
			`INSERT INTO chat_read_states AS state (chat_id, user_id, last_read_message_id)
			VALUES ($1, $2, $3)
			ON CONFLICT (chat_id, user_id) DO UPDATE
			SET last_read_message_id = EXCLUDED.last_read_message_id
			WHERE ($4::timestamptz, EXCLUDED.last_read_message_id) > (
				SELECT created_at, id FROM chat_messages
				WHERE chat_id = state.chat_id AND id = state.last_read_message_id
			)`,
			input.ChatID,
			input.ReaderID,
			input.LastReadMessageID,
			messageCreatedAt,
		)
		if err != nil {
			return fmt.Errorf("save chat read state: %w", err)
		}
		output.Advanced = result.RowsAffected() > 0

		var row chatReadStateRow
		err = tx.QueryRow(
			ctx,
			`SELECT state.chat_id, state.user_id, state.last_read_message_id,
				(SELECT count(*) FROM chat_messages AS unread
				 WHERE unread.chat_id = state.chat_id AND unread.sender_id <> $2
				   AND (unread.created_at, unread.id) > (cursor.created_at, cursor.id))
			FROM chat_read_states AS state
			JOIN chat_messages AS cursor ON cursor.chat_id = state.chat_id AND cursor.id = state.last_read_message_id
			WHERE state.chat_id = $1 AND state.user_id = $2`,
			input.ChatID,
			input.ReaderID,
		).Scan(
			&row.ChatID,
			&row.ReaderID,
			&row.LastReadMessageID,
			&row.UnreadCount,
		)
		if err != nil {
			return fmt.Errorf("read saved chat read state: %w", err)
		}
		output.State = *chatReadStateToDomain(row)
		return nil
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return &output, nil
}
