package postgres

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *StoredFileRepository) activateAvatar(ctx context.Context, tx pgx.Tx, userID uint, bucket string, uploadID uuid.UUID) (*domain.StoredFile, error) {
	owner, purpose, expected, err := lockPendingUpload(ctx, tx, uploadID)
	if err != nil {
		return nil, err
	}
	if owner != userID || purpose != domain.FileAvatar || expected != 1 {
		return nil, domain.ErrForbidden
	}
	rows, err := tx.Query(
		ctx,
		`SELECT `+storedFileColumns+` FROM stored_files f WHERE upload_id = $1 ORDER BY id FOR UPDATE`,
		uploadID,
	)
	if err != nil {
		return nil, err
	}
	files, err := pgx.CollectRows(rows, pgx.RowToStructByPos[storedFileRow])
	if err != nil {
		return nil, err
	}
	if len(files) != 1 {
		return nil, domain.ErrUploadExpired
	}
	file := files[0]
	if file.OwnerID == nil || *file.OwnerID != userID || file.Purpose != domain.FileAvatar ||
		file.StorageKind != domain.FilePublic || file.Bucket != bucket || file.Status != domain.FileUploaded {
		return nil, domain.ErrUploadExpired
	}
	_, err = tx.Exec(
		ctx,
		`UPDATE stored_files SET status = 'active', state_version = state_version + 1,
		updated_at = clock_timestamp() WHERE id = $1`,
		file.ID,
	)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(
		ctx,
		`UPDATE file_uploads SET status = 'committed', completed_at = clock_timestamp() WHERE id = $1`,
		uploadID,
	)
	if err != nil {
		return nil, err
	}
	file.Status = domain.FileActive
	file.StateVersion++
	result := storedFileToDomain(file)
	return &result, nil
}

func (r *StoredFileRepository) trackAvatar(ctx context.Context, tx pgx.Tx, userID uint, bucket string, key *string, fileID *uint) (*uint, error) {
	if key == nil || *key == "" {
		if fileID != nil {
			return nil, errors.New("registered avatar has no object key")
		}
		return nil, nil
	}
	if fileID == nil {
		var id uint
		err := tx.QueryRow(
			ctx,
			`INSERT INTO stored_files(owner_user_id, purpose, storage_kind, bucket, object_key, filename, status)
			VALUES ($1, 'avatar', 'public', $2, $3, 'avatar', 'active')
			ON CONFLICT (bucket, object_key) DO NOTHING RETURNING id`,
			userID, bucket, key,
		).Scan(&id)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}
	var id uint
	var owner *uint
	var purpose, status string
	var foundBucket, foundKey string
	err := tx.QueryRow(
		ctx,
		`SELECT id, owner_user_id, purpose, status, bucket, object_key FROM stored_files
		WHERE ($1::bigint IS NOT NULL AND id = $1)
		OR ($1::bigint IS NULL AND bucket = $2 AND object_key = $3) FOR UPDATE`,
		fileID, bucket, key,
	).Scan(
		&id,
		&owner,
		&purpose,
		&status,
		&foundBucket,
		&foundKey,
	)
	if err != nil {
		return nil, err
	}
	if owner == nil || *owner != userID || purpose != domain.FileAvatar || status != domain.FileActive || foundBucket != bucket || foundKey != *key {
		return nil, fmt.Errorf("avatar registry conflicts with reference of user %d", userID)
	}
	if fileID == nil {
		_, err = tx.Exec(
			ctx,
			`UPDATE users SET avatar_file_id = $2 WHERE id = $1`,
			userID, id,
		)
		if err != nil {
			return nil, err
		}
	}
	return &id, nil
}

func (r *StoredFileRepository) clearAvatar(ctx context.Context, tx pgx.Tx, userID uint, bucket string, key *string, fileID *uint) error {
	id, err := r.trackAvatar(ctx, tx, userID, bucket, key, fileID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(
		ctx,
		`UPDATE users SET avatar_key = NULL, avatar_file_id = NULL WHERE id = $1`,
		userID,
	)
	if err != nil {
		return err
	}
	if id != nil {
		return r.markFileForDeletion(ctx, tx, *id)
	}
	return nil
}
