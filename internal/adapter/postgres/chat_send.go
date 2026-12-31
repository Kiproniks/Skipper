package postgres

import (
	"bytes"
	"context"
	"errors"

	"skipper-backend/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *ChatRepository) SendMessage(ctx context.Context, message domain.ChatMessage, uploadID *uuid.UUID) (*domain.ChatMessageResult, error) {
	var result domain.ChatMessageResult
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		access, err := lockAccessibleChat(ctx, tx, message.ChatID, message.SenderID)
		if err != nil {
			return err
		}
		result.ParticipantIDs = access.ParticipantIDs
		var incoming *domain.StoredFile
		if uploadID != nil {
			if access.Kind != domain.ChatDispute {
				return domain.ErrValidation
			}
			incoming, err = r.files.lockChatUpload(ctx, tx, message.SenderID, *uploadID)
			if err != nil {
				return err
			}
		}
		existing, err := readRepeatedChatMessage(ctx, tx, message)
		if err != nil {
			return err
		}
		if existing != nil {
			stored, err := readChatMessageFile(ctx, tx, existing.ID)
			if err != nil {
				return err
			}
			if existing.Text != message.Text || !sameChatFile(stored, incoming) {
				return domain.ErrChatMessageConflict
			}
			if stored != nil {
				existing.Attachments = []domain.FileAttachment{chatFileAttachment(*stored)}
			}
			result.Message = *existing
			return nil
		}
		if access.Kind == domain.ChatDispute && access.DisputeStatus == domain.DisputeClosed {
			return domain.ErrDisputeClosed
		}
		var row chatMessageRow
		err = tx.QueryRow(
			ctx,
			`INSERT INTO chat_messages (chat_id, sender_id, type, text, client_message_id, created_at)
			VALUES ($1, $2, 'text', $3, $4, clock_timestamp())
			RETURNING id, chat_id, sender_id, type, text, client_message_id, created_at`,
			message.ChatID,
			message.SenderID,
			message.Text,
			message.ClientMessageID,
		).Scan(
			&row.ID,
			&row.ChatID,
			&row.SenderID,
			&row.Type,
			&row.Text,
			&row.ClientMessageID,
			&row.CreatedAt,
		)
		if err != nil {
			return err
		}
		result.Message = *chatMessageToDomain(row)
		if incoming != nil {
			err = r.files.attachChatMessage(ctx, tx, result.Message.ID, *uploadID, *incoming)
			if err != nil {
				return err
			}
			result.Message.Attachments = []domain.FileAttachment{chatFileAttachment(*incoming)}
		}
		result.Created = true
		if access.Kind == domain.ChatDirect {
			restored, err := restoreChat(ctx, tx, message.ChatID, *access.PeerID)
			if err != nil {
				return err
			}
			if restored {
				result.RestoredUserID = access.PeerID
			}
		}
		return nil
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return &result, nil
}

func readRepeatedChatMessage(ctx context.Context, tx pgx.Tx, message domain.ChatMessage) (*domain.ChatMessage, error) {
	var row chatMessageRow
	err := tx.QueryRow(
		ctx,
		`SELECT id, chat_id, sender_id, type, text, client_message_id, created_at
		FROM chat_messages
		WHERE chat_id = $1 AND sender_id = $2 AND client_message_id = $3`,
		message.ChatID,
		message.SenderID,
		message.ClientMessageID,
	).Scan(
		&row.ID,
		&row.ChatID,
		&row.SenderID,
		&row.Type,
		&row.Text,
		&row.ClientMessageID,
		&row.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return chatMessageToDomain(row), nil
}

func sameChatFile(first, second *domain.StoredFile) bool {
	if first == nil || second == nil {
		return first == nil && second == nil
	}
	return first.Filename == second.Filename && first.SizeBytes == second.SizeBytes && first.ContentType == second.ContentType && bytes.Equal(first.Checksum, second.Checksum)
}

func (r *ChatRepository) CheckMessageUpload(ctx context.Context, chatID, userID uint, clientID string) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		access, err := lockAccessibleChat(ctx, tx, chatID, userID)
		if err != nil {
			return err
		}
		if access.Kind != domain.ChatDispute {
			return &domain.FieldError{
				Err:    domain.ErrValidation,
				Fields: map[string]string{"file": "attachments are only available in dispute chats"},
			}
		}
		if access.DisputeStatus == domain.DisputeClosed {
			var exists bool
			err = tx.QueryRow(
				ctx,
				`SELECT EXISTS (
					SELECT 1 FROM chat_messages
					WHERE chat_id = $1 AND sender_id = $2 AND client_message_id = $3
				)`,
				chatID,
				userID,
				clientID,
			).Scan(&exists)
			if err != nil {
				return err
			}
			if !exists {
				return domain.ErrDisputeClosed
			}
		}
		return nil
	})
	return classifyPostgresError(err)
}
