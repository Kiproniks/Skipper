package postgres

import (
	"context"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ChatRepository struct {
	pool  *pgxpool.Pool
	files *StoredFileRepository
}

func NewChatRepository(pool *pgxpool.Pool, files *StoredFileRepository) *ChatRepository {
	return &ChatRepository{
		pool:  pool,
		files: files,
	}
}

func (r *ChatRepository) ListByUserID(ctx context.Context, userID uint) ([]domain.ChatListItem, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT c.id, c.created_at, peer.id, peer.name, peer.last_name, peer.avatar_key,
			last_message.id, c.id, last_message.sender_id, last_message.type,
			last_message.text, last_message.client_message_id, last_message.created_at,
			(SELECT count(*) FROM chat_messages AS unread
			 WHERE unread.chat_id = c.id AND unread.sender_id = peer.id
			   AND (self_cursor.id IS NULL OR (unread.created_at, unread.id) > (self_cursor.created_at, self_cursor.id))),
			offer.id, offer.chat_id, offer.mentor_id, offer.mentee_id, offer.title, offer.description,
			offer.starts_at, offer.duration_minutes, offer.price, offer.consultation_type, offer.sessions_count,
			CASE WHEN offer.status='pending' AND offer.expires_at<=statement_timestamp() THEN 'rejected' ELSE offer.status END,
			offer.created_at, offer.expires_at,
			CASE WHEN offer.status='pending' AND offer.expires_at<=statement_timestamp() THEN offer.expires_at ELSE offer.decided_at END
		FROM chats c
		JOIN users AS viewer ON viewer.id = $1 AND viewer.disabled_at IS NULL
		JOIN users AS peer ON peer.id = CASE WHEN c.initiator_id = $1 THEN c.recipient_id ELSE c.initiator_id END
		LEFT JOIN LATERAL (
			SELECT id, sender_id, type, text, client_message_id, created_at, consultation_offer_id
			FROM chat_messages
			WHERE chat_id = c.id
			ORDER BY created_at DESC, id DESC
			LIMIT 1
		) AS last_message ON TRUE
		LEFT JOIN consultation_offers AS offer ON offer.id=last_message.consultation_offer_id
		LEFT JOIN chat_read_states AS self_state ON self_state.chat_id = c.id AND self_state.user_id = $1
		LEFT JOIN chat_messages AS self_cursor ON self_cursor.id = self_state.last_read_message_id
		WHERE c.kind='direct' AND ((c.initiator_id = $1 AND c.initiator_hidden_at IS NULL)
		   OR (c.recipient_id = $1 AND c.recipient_hidden_at IS NULL
		       AND (c.recipient_opened_at IS NOT NULL OR last_message.id IS NOT NULL)))
		ORDER BY last_message.created_at DESC NULLS LAST, last_message.id DESC NULLS LAST, c.created_at DESC, c.id DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("query chats: %w", classifyPostgresError(err))
	}
	defer rows.Close()

	var items []domain.ChatListItem
	for rows.Next() {
		var row chatListRow
		err = rows.Scan(
			&row.ID,
			&row.CreatedAt,
			&row.ParticipantID,
			&row.ParticipantName,
			&row.ParticipantLastName,
			&row.ParticipantAvatar,
			&row.LastMessage.ID,
			&row.LastMessage.ChatID,
			&row.LastMessage.SenderID,
			&row.LastMessage.Type,
			&row.LastMessage.Text,
			&row.LastMessage.ClientMessageID,
			&row.LastMessage.CreatedAt,
			&row.UnreadCount,
			&row.LastMessage.Offer.ID,
			&row.LastMessage.Offer.ChatID,
			&row.LastMessage.Offer.MentorID,
			&row.LastMessage.Offer.MenteeID,
			&row.LastMessage.Offer.Title,
			&row.LastMessage.Offer.Description,
			&row.LastMessage.Offer.StartsAt,
			&row.LastMessage.Offer.DurationMinutes,
			&row.LastMessage.Offer.Price,
			&row.LastMessage.Offer.ConsultationType,
			&row.LastMessage.Offer.SessionsCount,
			&row.LastMessage.Offer.Status,
			&row.LastMessage.Offer.CreatedAt,
			&row.LastMessage.Offer.ExpiresAt,
			&row.LastMessage.Offer.DecidedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan chat: %w", classifyPostgresError(err))
		}
		items = append(items, chatListRowToDomain(row))
	}
	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("read chats: %w", classifyPostgresError(err))
	}

	return items, nil
}

func (r *ChatRepository) GetHistory(ctx context.Context, chatID, userID uint) (*domain.ChatHistory, error) {
	var history *domain.ChatHistory
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		access, err := lockAccessibleChat(ctx, tx, chatID, userID)
		if err != nil {
			return err
		}
		rows, err := tx.Query(
			ctx,
			`SELECT message.id, c.id, message.sender_id, message.type, message.text, message.client_message_id, message.created_at,
			self_state.last_read_message_id, peer_state.last_read_message_id,
			count(*) FILTER (
				WHERE message.sender_id <> $2
				  AND (self_cursor.id IS NULL OR (message.created_at, message.id) > (self_cursor.created_at, self_cursor.id))
			) OVER () AS unread_count,
			offer.id, offer.chat_id, offer.mentor_id, offer.mentee_id, offer.title, offer.description,
			offer.starts_at, offer.duration_minutes, offer.price, offer.consultation_type, offer.sessions_count,
			CASE WHEN offer.status='pending' AND offer.expires_at<=statement_timestamp() THEN 'rejected' ELSE offer.status END,
			offer.created_at, offer.expires_at,
			CASE WHEN offer.status='pending' AND offer.expires_at<=statement_timestamp() THEN offer.expires_at ELSE offer.decided_at END
		FROM chats c
		JOIN users AS viewer ON viewer.id = $2 AND viewer.disabled_at IS NULL
		LEFT JOIN chat_messages AS message ON message.chat_id = c.id
		LEFT JOIN consultation_offers AS offer ON offer.id=message.consultation_offer_id
		LEFT JOIN chat_read_states AS self_state ON self_state.chat_id = c.id AND self_state.user_id = $2
		LEFT JOIN chat_read_states AS peer_state ON peer_state.chat_id = c.id
			AND peer_state.user_id = $3::bigint
		LEFT JOIN chat_messages AS self_cursor ON self_cursor.id = self_state.last_read_message_id
		WHERE c.id = $1
		ORDER BY message.created_at, message.id`,
			chatID,
			userID,
			access.PeerID,
		)
		if err != nil {
			return fmt.Errorf("query chat history: %w", classifyPostgresError(err))
		}
		defer rows.Close()

		for rows.Next() {
			var row chatHistoryRow
			err = rows.Scan(
				&row.Message.ID,
				&row.Message.ChatID,
				&row.Message.SenderID,
				&row.Message.Type,
				&row.Message.Text,
				&row.Message.ClientMessageID,
				&row.Message.CreatedAt,
				&row.SelfReadMessageID,
				&row.PeerReadMessageID,
				&row.UnreadCount,
				&row.Message.Offer.ID,
				&row.Message.Offer.ChatID,
				&row.Message.Offer.MentorID,
				&row.Message.Offer.MenteeID,
				&row.Message.Offer.Title,
				&row.Message.Offer.Description,
				&row.Message.Offer.StartsAt,
				&row.Message.Offer.DurationMinutes,
				&row.Message.Offer.Price,
				&row.Message.Offer.ConsultationType,
				&row.Message.Offer.SessionsCount,
				&row.Message.Offer.Status,
				&row.Message.Offer.CreatedAt,
				&row.Message.Offer.ExpiresAt,
				&row.Message.Offer.DecidedAt,
			)
			if err != nil {
				return fmt.Errorf("scan chat history: %w", classifyPostgresError(err))
			}
			if history == nil {
				history = &domain.ChatHistory{
					SelfReadMessageID: row.SelfReadMessageID,
					PeerReadMessageID: row.PeerReadMessageID,
					UnreadCount:       row.UnreadCount,
				}
			}
			message := chatMessageToDomain(row.Message)
			if message != nil {
				history.Messages = append(history.Messages, *message)
			}
		}
		err = rows.Err()
		if err != nil {
			return fmt.Errorf("read chat history: %w", classifyPostgresError(err))
		}

		rows.Close()
		return loadChatAttachments(ctx, tx, history)
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return history, nil
}
