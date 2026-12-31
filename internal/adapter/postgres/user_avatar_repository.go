package postgres

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *UserRepository) SetAvatar(ctx context.Context, userID uint, uploadID uuid.UUID) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var key *string
		var fileID *uint
		err := tx.QueryRow(
			ctx,
			`SELECT avatar_key, avatar_file_id FROM users
			WHERE id = $1 AND disabled_at IS NULL FOR UPDATE`,
			userID,
		).Scan(
			&key,
			&fileID,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrUserNotFound
		}
		if err != nil {
			return err
		}
		if fileID != nil {
			var alreadyActive bool
			err = tx.QueryRow(
				ctx,
				`SELECT EXISTS(SELECT 1 FROM stored_files WHERE id = $1 AND upload_id = $2
				AND owner_user_id = $3 AND purpose = 'avatar' AND status = 'active'
				AND bucket = $4 AND object_key = $5)`,
				fileID, uploadID, userID, r.avatarBucket, key,
			).Scan(&alreadyActive)
			if err != nil {
				return err
			}
			if alreadyActive {
				return nil
			}
		}
		oldFileID, err := r.files.trackAvatar(ctx, tx, userID, r.avatarBucket, key, fileID)
		if err != nil {
			return err
		}
		file, err := r.files.activateAvatar(ctx, tx, userID, r.avatarBucket, uploadID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(
			ctx,
			`UPDATE users SET avatar_key = $2, avatar_file_id = $3 WHERE id = $1`,
			userID, file.ObjectKey, file.ID,
		)
		if err != nil {
			return err
		}
		if oldFileID != nil {
			return r.files.markFileForDeletion(ctx, tx, *oldFileID)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("set user avatar: %w", classifyPostgresError(err))
	}
	return nil
}

func (r *UserRepository) DeleteAvatar(ctx context.Context, userID uint) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var key *string
		var fileID *uint
		err := tx.QueryRow(
			ctx,
			`SELECT avatar_key, avatar_file_id FROM users
			WHERE id = $1 AND disabled_at IS NULL FOR UPDATE`,
			userID,
		).Scan(
			&key,
			&fileID,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrUserNotFound
		}
		if err != nil {
			return err
		}
		return r.files.clearAvatar(ctx, tx, userID, r.avatarBucket, key, fileID)
	})
	return classifyPostgresError(err)
}
