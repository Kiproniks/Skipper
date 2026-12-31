package postgres

import (
	"context"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *ChatRepository) Hide(ctx context.Context, chatID, userID uint) (bool, error) {
	var changed bool
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		access, err := lockAccessibleChat(ctx, tx, chatID, userID)
		if err != nil {
			return err
		}
		if access.Kind != domain.ChatDirect {
			return domain.ErrChatNotFound
		}

		result, err := tx.Exec(
			ctx,
			`UPDATE chats
			SET initiator_hidden_at = CASE WHEN initiator_id = $2 THEN clock_timestamp() ELSE initiator_hidden_at END,
			    recipient_hidden_at = CASE WHEN recipient_id = $2 THEN clock_timestamp() ELSE recipient_hidden_at END
			WHERE id = $1
			  AND ((initiator_id = $2 AND initiator_hidden_at IS NULL)
			    OR (recipient_id = $2 AND recipient_hidden_at IS NULL))`,
			chatID,
			userID,
		)
		if err != nil {
			return fmt.Errorf("hide participant chat: %w", err)
		}
		changed = result.RowsAffected() > 0
		return nil
	})
	if err != nil {
		return false, classifyPostgresError(err)
	}
	return changed, nil
}

func restoreChat(ctx context.Context, tx pgx.Tx, chatID, userID uint) (bool, error) {
	result, err := tx.Exec(
		ctx,
		`UPDATE chats
		SET initiator_hidden_at = CASE WHEN initiator_id = $2 THEN NULL ELSE initiator_hidden_at END,
		    recipient_hidden_at = CASE WHEN recipient_id = $2 THEN NULL ELSE recipient_hidden_at END
		WHERE id = $1 AND kind = 'direct'
		  AND ((initiator_id = $2 AND initiator_hidden_at IS NOT NULL)
		    OR (recipient_id = $2 AND recipient_hidden_at IS NOT NULL))`,
		chatID,
		userID,
	)
	if err != nil {
		return false, fmt.Errorf("restore participant chat: %w", err)
	}
	return result.RowsAffected() > 0, nil
}
