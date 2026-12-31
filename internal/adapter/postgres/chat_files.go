package postgres

import (
	"context"
	"errors"

	"skipper-backend/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *StoredFileRepository) lockChatUpload(ctx context.Context, tx pgx.Tx, userID uint, uploadID uuid.UUID) (*domain.StoredFile, error) {
	ownerID, purpose, expected, err := lockPendingUpload(ctx, tx, uploadID)
	if err != nil {
		return nil, err
	}
	if ownerID != userID || purpose != domain.FileChat || expected != 1 {
		return nil, domain.ErrUploadExpired
	}
	rows, err := tx.Query(
		ctx,
		`SELECT `+storedFileColumns+`
		FROM stored_files f
		WHERE upload_id = $1
		ORDER BY f.id
		FOR UPDATE`,
		uploadID,
	)
	if err != nil {
		return nil, err
	}
	data, err := pgx.CollectRows(rows, pgx.RowToStructByPos[storedFileRow])
	if err != nil {
		return nil, err
	}
	if len(data) != 1 {
		return nil, domain.ErrUploadExpired
	}
	file := storedFileToDomain(data[0])
	if file.OwnerID == nil || *file.OwnerID != userID || file.Status != domain.FileUploaded || file.Purpose != domain.FileChat || file.StorageKind != domain.FilePrivate {
		return nil, domain.ErrUploadExpired
	}
	return &file, nil
}

func (r *StoredFileRepository) attachChatMessage(ctx context.Context, tx pgx.Tx, messageID uint, uploadID uuid.UUID, file domain.StoredFile) error {
	_, err := tx.Exec(
		ctx,
		`INSERT INTO chat_message_attachments (message_id, file_id)
		VALUES ($1, $2)`,
		messageID,
		file.ID,
	)
	if err != nil {
		return err
	}
	_, err = tx.Exec(
		ctx,
		`UPDATE stored_files
		SET status = 'active', state_version = state_version + 1, updated_at = clock_timestamp()
		WHERE id = $1`,
		file.ID,
	)
	if err != nil {
		return err
	}
	_, err = tx.Exec(
		ctx,
		`UPDATE file_uploads
		SET status = 'committed', completed_at = clock_timestamp()
		WHERE id = $1`,
		uploadID,
	)
	return err
}

func readChatMessageFile(ctx context.Context, tx pgx.Tx, messageID uint) (*domain.StoredFile, error) {
	rows, err := tx.Query(
		ctx,
		`SELECT `+storedFileColumns+`
		FROM stored_files f
		JOIN chat_message_attachments a ON a.file_id = f.id
		WHERE a.message_id = $1 AND f.status = 'active'`,
		messageID,
	)
	if err != nil {
		return nil, err
	}
	row, err := pgx.CollectOneRow(rows, pgx.RowToStructByPos[storedFileRow])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	item := storedFileToDomain(row)
	return &item, nil
}

func loadChatAttachments(ctx context.Context, tx pgx.Tx, history *domain.ChatHistory) error {
	if history == nil || len(history.Messages) == 0 {
		return nil
	}
	rows, err := tx.Query(
		ctx,
		`SELECT a.message_id, f.id, f.filename, f.content_type, f.size_bytes
		FROM chat_message_attachments a
		JOIN chat_messages m ON m.id = a.message_id
		JOIN stored_files f ON f.id = a.file_id AND f.status = 'active'
		WHERE m.chat_id = $1`,
		history.Messages[0].ChatID,
	)
	if err != nil {
		return err
	}
	defer rows.Close()
	attachments := make(map[uint]domain.FileAttachment)
	for rows.Next() {
		var messageID uint
		var row fileAttachmentRow
		err = rows.Scan(
			&messageID,
			&row.ID,
			&row.Filename,
			&row.ContentType,
			&row.SizeBytes,
		)
		if err != nil {
			return err
		}
		attachments[messageID] = domain.FileAttachment(row)
	}
	err = rows.Err()
	if err != nil {
		return err
	}
	for i := range history.Messages {
		file, ok := attachments[history.Messages[i].ID]
		if ok {
			history.Messages[i].Attachments = []domain.FileAttachment{file}
		}
	}
	return nil
}

func (r *ChatRepository) DownloadAttachment(ctx context.Context, chatID, userID, fileID uint) (*domain.StoredFile, error) {
	var file *domain.StoredFile
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		_, err := lockAccessibleChat(ctx, tx, chatID, userID)
		if err != nil {
			return err
		}
		rows, err := tx.Query(
			ctx,
			`SELECT `+storedFileColumns+`
			FROM stored_files f
			JOIN chat_message_attachments a ON a.file_id = f.id
			JOIN chat_messages m ON m.id = a.message_id
			WHERE m.chat_id = $1 AND f.id = $2
			  AND f.status = 'active' AND f.purpose = 'chat_attachment'`,
			chatID,
			fileID,
		)
		if err != nil {
			return err
		}
		row, err := pgx.CollectOneRow(rows, pgx.RowToStructByPos[storedFileRow])
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrChatNotFound
		}
		if err != nil {
			return err
		}
		item := storedFileToDomain(row)
		file = &item
		return nil
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return file, nil
}
