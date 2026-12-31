package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"skipper-backend/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *StoredFileRepository) Abort(ctx context.Context, id uuid.UUID) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error { return r.abortUpload(ctx, tx, id, false) })
	return classifyPostgresError(err)
}

func (r *StoredFileRepository) abortUserUploads(ctx context.Context, tx pgx.Tx, userID uint) error {
	rows, err := tx.Query(
		ctx,
		`SELECT id FROM file_uploads WHERE owner_user_id = $1 AND status = 'pending'
		ORDER BY id FOR UPDATE`,
		userID,
	)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	for _, id := range ids {
		err = r.abortUpload(ctx, tx, id, false)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *StoredFileRepository) abortUpload(ctx context.Context, tx pgx.Tx, id uuid.UUID, expiredOnly bool) error {
	var status string
	var expired bool
	err := tx.QueryRow(
		ctx,
		`SELECT status,expires_at<=clock_timestamp() 
		FROM file_uploads 
		WHERE id=$1 FOR UPDATE`,
		id,
	).Scan(
		&status,
		&expired,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if status != "pending" || (expiredOnly && !expired) {
		return nil
	}
	_, err = tx.Exec(
		ctx,
		`UPDATE file_uploads 
		SET status='aborted',completed_at=clock_timestamp() 
		WHERE id=$1`,
		id,
	)
	if err != nil {
		return err
	}
	rows, err := tx.Query(
		ctx,
		`SELECT id 
		FROM stored_files 
		WHERE upload_id=$1 
		AND status IN ('pending','uploaded') 
		ORDER BY id 
		FOR UPDATE`,
		id,
	)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uint])
	if err != nil {
		return err
	}
	for _, fileID := range ids {
		err = r.markFileForDeletion(ctx, tx, fileID)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *StoredFileRepository) markFileForDeletion(ctx context.Context, tx pgx.Tx, id uint) error {
	var version int64
	err := tx.QueryRow(
		ctx,
		`UPDATE stored_files 
		SET reconcile_required=reconcile_required OR status='pending',
        status='delete_pending',state_version=state_version+1,
		delete_requested_at=COALESCE(delete_requested_at,clock_timestamp()),
        deleted_at=NULL,reconcile_after=NULL,updated_at=clock_timestamp()
        WHERE id=$1 AND status IN ('pending','uploaded','active','deleted') 
		RETURNING state_version`,
		id,
	).Scan(&version)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return r.queue.ScheduleFileDeletion(ctx, tx, id, version)
}

func (r *StoredFileRepository) Expire(ctx context.Context, id uuid.UUID) (*time.Time, error) {
	var due *time.Time
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var status string
		var expires, now time.Time
		err := tx.QueryRow(
			ctx,
			`SELECT status,expires_at,clock_timestamp() 
			FROM file_uploads 
			WHERE id=$1 
			FOR UPDATE`,
			id,
		).Scan(
			&status,
			&expires,
			&now,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if status != "pending" {
			return nil
		}
		if now.Before(expires) {
			due = &expires
			return nil
		}
		return r.abortUpload(ctx, tx, id, true)
	})
	return due, classifyPostgresError(err)
}

func (r *StoredFileRepository) cleanupFile(ctx context.Context, id uint, version int64, status string) (*domain.StoredFile, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT f.id, f.bucket, f.object_key,
		(EXISTS(SELECT 1 FROM chat_message_attachments WHERE file_id = f.id)
		OR EXISTS(SELECT 1 FROM mentor_application_attachments WHERE file_id = f.id)
		OR EXISTS(SELECT 1 FROM users WHERE avatar_file_id = f.id
		OR (f.purpose = 'avatar' AND avatar_key = f.object_key)))
        FROM stored_files f 
		WHERE f.id=$1 AND f.state_version=$2 AND f.status=$3`,
		id, version, status,
	)
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	type cleanupFileRow struct {
		ID            uint
		Bucket        string
		ObjectKey     string
		HasAttachment bool
	}
	row, err := pgx.CollectOneRow(rows, pgx.RowToStructByPos[cleanupFileRow])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	if row.HasAttachment {
		return nil, fmt.Errorf("file %d awaiting cleanup is still attached", id)
	}
	return &domain.StoredFile{
		ID:           row.ID,
		Bucket:       row.Bucket,
		ObjectKey:    row.ObjectKey,
		Status:       status,
		StateVersion: version,
	}, nil
}

func (r *StoredFileRepository) DeletionFile(ctx context.Context, id uint, version int64) (*domain.StoredFile, error) {
	return r.cleanupFile(ctx, id, version, domain.FileDeletePending)
}
func (r *StoredFileRepository) ReconcileFile(ctx context.Context, id uint, version int64) (*domain.StoredFile, error) {
	return r.cleanupFile(ctx, id, version, domain.FileDeleted)
}

func (r *StoredFileRepository) CompleteDeletion(ctx context.Context, id uint, version int64) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var nextVersion int64
		var reconcile bool
		err := tx.QueryRow(
			ctx,
			`UPDATE stored_files 
			SET status='deleted',deleted_at=clock_timestamp(),updated_at=clock_timestamp(),
            state_version=state_version+1,last_error=NULL,
			reconcile_after=CASE WHEN reconcile_required THEN clock_timestamp()+INTERVAL '10 minutes' END
            WHERE id=$1 AND state_version=$2 AND status='delete_pending' 
			RETURNING state_version,reconcile_required`,
			id, version,
		).Scan(
			&nextVersion,
			&reconcile,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if reconcile {
			return r.queue.ScheduleFileReconcile(ctx, tx, id, nextVersion, time.Now().Add(10*time.Minute))
		}
		return nil
	})
	return classifyPostgresError(err)
}

func (r *StoredFileRepository) RequeueDeletion(ctx context.Context, id uint, version int64) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var current int64
		err := tx.QueryRow(
			ctx,
			`SELECT state_version 
			FROM stored_files 
			WHERE id=$1 
			AND state_version=$2 AND status='deleted' 
			FOR UPDATE`,
			id, version,
		).Scan(&current)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		return r.markFileForDeletion(ctx, tx, id)
	})
	return classifyPostgresError(err)
}

func (r *StoredFileRepository) DeferReconcile(ctx context.Context, id uint, version int64) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(
			ctx,
			`UPDATE stored_files 
			SET reconcile_after=clock_timestamp()+INTERVAL '1 hour',
			state_version=state_version+1,updated_at=clock_timestamp(),last_error=NULL
            WHERE id=$1 AND state_version=$2 AND status='deleted' AND reconcile_required`,
			id, version,
		)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		return r.queue.ScheduleFileReconcile(ctx, tx, id, version+1, time.Now().Add(time.Hour))
	})
	return classifyPostgresError(err)
}

func (r *StoredFileRepository) RecordError(ctx context.Context, id uint, version int64, message string) error {
	text := []rune(message)
	if len(text) > 2000 {
		text = text[:2000]
	}
	_, err := r.pool.Exec(
		ctx,
		`UPDATE stored_files 
		SET last_error=$3,updated_at=clock_timestamp() 
		WHERE id=$1 AND state_version=$2`,
		id, version, string(text),
	)
	return classifyPostgresError(err)
}
