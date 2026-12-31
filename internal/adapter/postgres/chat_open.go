package postgres

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

type chatOpenAccess struct {
	initiatorRole       string
	recipientRole       string
	existingChat        bool
	acceptingNewClients *bool
}

func (r *ChatRepository) Open(ctx context.Context, userID, recipientID uint) (*domain.ChatOpenResult, error) {
	var chatID uint
	var result domain.ChatOpenResult
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		initiatorRole, recipientRole, err := lockChatUserRoles(ctx, tx, userID, recipientID)
		if err != nil {
			return err
		}
		var storedRecipientID uint
		chatID, storedRecipientID, err = findChatByParticipants(ctx, tx, userID, recipientID)
		if err != nil {
			return err
		}

		var acceptingNewClients *bool
		if chatID == 0 && recipientRole == domain.MentorRole {
			acceptingNewClients, err = lockChatRecipientAvailability(ctx, tx, recipientID)
			if err != nil {
				return err
			}
		}
		err = authorizeChatOpen(chatOpenAccess{
			initiatorRole:       initiatorRole,
			recipientRole:       recipientRole,
			existingChat:        chatID != 0,
			acceptingNewClients: acceptingNewClients,
		})
		if err != nil {
			return err
		}

		if chatID == 0 {
			chatID, err = insertChat(ctx, tx, userID, recipientID)
			if err != nil {
				return err
			}
			if chatID != 0 {
				result.Created = true
				return nil
			}

			chatID, storedRecipientID, err = findChatByParticipants(ctx, tx, userID, recipientID)
			if err != nil {
				return err
			}
		}

		if storedRecipientID == userID {
			err = markChatRecipientOpened(ctx, tx, chatID)
			if err != nil {
				return err
			}
		}
		result.Restored, err = restoreChat(ctx, tx, chatID, userID)
		return err
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	result.ChatID = chatID
	return &result, nil
}

func authorizeChatOpen(access chatOpenAccess) error {
	if access.initiatorRole == "" {
		return domain.ErrForbidden
	}
	if access.existingChat {
		return nil
	}
	if access.recipientRole == "" {
		return domain.ErrNotFound
	}

	switch {
	case access.initiatorRole == domain.MentorRole && access.recipientRole == domain.DefaultUserRole:
		return nil
	case access.initiatorRole == domain.DefaultUserRole && access.recipientRole == domain.MentorRole:
		if access.acceptingNewClients == nil {
			return domain.ErrNotFound
		}
		if *access.acceptingNewClients {
			return nil
		}
	}
	return domain.ErrForbidden
}

func lockChatUserRoles(ctx context.Context, tx pgx.Tx, userID, recipientID uint) (string, string, error) {
	rows, err := tx.Query(
		ctx,
		`SELECT id, role FROM users
		WHERE id IN ($1, $2) AND disabled_at IS NULL
		ORDER BY id
		FOR NO KEY UPDATE`,
		userID,
		recipientID,
	)
	if err != nil {
		return "", "", fmt.Errorf("query active chat users: %w", err)
	}
	defer rows.Close()

	var initiatorRole, recipientRole string
	for rows.Next() {
		var id uint
		var role string
		err = rows.Scan(
			&id,
			&role,
		)
		if err != nil {
			return "", "", fmt.Errorf("scan active chat user: %w", err)
		}
		if id == userID {
			initiatorRole = role
		} else {
			recipientRole = role
		}
	}
	err = rows.Err()
	if err != nil {
		return "", "", fmt.Errorf("read active chat users: %w", err)
	}
	return initiatorRole, recipientRole, nil
}

func findChatByParticipants(ctx context.Context, tx pgx.Tx, userID, recipientID uint) (uint, uint, error) {
	var chatID, storedRecipientID uint
	err := tx.QueryRow(
		ctx,
		`SELECT id, recipient_id FROM chats
		WHERE kind='direct' AND LEAST(initiator_id, recipient_id) = LEAST($1::bigint, $2::bigint)
		  AND GREATEST(initiator_id, recipient_id) = GREATEST($1::bigint, $2::bigint)
		FOR UPDATE`,
		userID,
		recipientID,
	).Scan(
		&chatID,
		&storedRecipientID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, fmt.Errorf("find chat by participants: %w", err)
	}
	return chatID, storedRecipientID, nil
}

func lockChatRecipientAvailability(ctx context.Context, tx pgx.Tx, recipientID uint) (*bool, error) {
	var acceptingNewClients bool
	err := tx.QueryRow(
		ctx,
		`SELECT accepting_new_clients
		FROM mentor_profiles
		WHERE user_id = $1
		FOR SHARE`,
		recipientID,
	).Scan(&acceptingNewClients)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read recipient profile: %w", err)
	}
	return &acceptingNewClients, nil
}

func insertChat(ctx context.Context, tx pgx.Tx, userID, recipientID uint) (uint, error) {
	var chatID uint
	err := tx.QueryRow(
		ctx,
		`INSERT INTO chats (initiator_id, recipient_id)
		VALUES ($1, $2)
		ON CONFLICT ((LEAST(initiator_id, recipient_id)), (GREATEST(initiator_id, recipient_id))) DO NOTHING
		RETURNING id`,
		userID,
		recipientID,
	).Scan(&chatID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("insert chat: %w", err)
	}
	return chatID, nil
}

func markChatRecipientOpened(ctx context.Context, tx pgx.Tx, chatID uint) error {
	_, err := tx.Exec(
		ctx,
		`UPDATE chats 
		SET recipient_opened_at = clock_timestamp()
		WHERE id = $1 AND recipient_opened_at IS NULL`,
		chatID,
	)
	if err != nil {
		return fmt.Errorf("mark chat opened by recipient: %w", err)
	}
	return nil
}
