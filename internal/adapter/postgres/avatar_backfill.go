package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

func (r *StoredFileRepository) BackfillAvatars(ctx context.Context, bucket string) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(
			ctx,
			`LOCK TABLE users IN EXCLUSIVE MODE`,
		)
		if err != nil {
			return err
		}
		_, err = tx.Exec(
			ctx,
			`LOCK TABLE stored_files IN EXCLUSIVE MODE`,
		)
		if err != nil {
			return err
		}
		rows, err := tx.Query(
			ctx,
			`SELECT id, avatar_key, avatar_file_id, disabled_at FROM users
			WHERE avatar_key IS NOT NULL OR avatar_file_id IS NOT NULL ORDER BY id`,
		)
		if err != nil {
			return err
		}
		type avatarRow struct {
			ID         uint
			Key        *string
			FileID     *uint
			DisabledAt *time.Time
		}
		avatars, err := pgx.CollectRows(rows, pgx.RowToStructByPos[avatarRow])
		if err != nil {
			return err
		}
		for _, avatar := range avatars {
			if avatar.DisabledAt != nil || (avatar.Key != nil && *avatar.Key == "") {
				err = r.clearAvatar(ctx, tx, avatar.ID, bucket, avatar.Key, avatar.FileID)
			} else {
				_, err = r.trackAvatar(ctx, tx, avatar.ID, bucket, avatar.Key, avatar.FileID)
			}
			if err != nil {
				return err
			}
		}
		rows, err = tx.Query(
			ctx,
			`SELECT f.id FROM stored_files f WHERE f.purpose = 'avatar' AND f.status = 'active'
			AND NOT EXISTS(SELECT 1 FROM users WHERE avatar_file_id = f.id OR avatar_key = f.object_key)
			ORDER BY f.id FOR UPDATE OF f`,
		)
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[uint])
		if err != nil {
			return err
		}
		for _, id := range ids {
			err = r.markFileForDeletion(ctx, tx, id)
			if err != nil {
				return err
			}
		}
		return nil
	})
	return classifyPostgresError(err)
}
