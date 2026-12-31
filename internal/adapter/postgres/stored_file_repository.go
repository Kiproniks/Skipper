package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"skipper-backend/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const storedFileColumns = `f.id, f.upload_id, f.owner_user_id, f.purpose, f.storage_kind,
f.bucket, f.object_key, f.filename, f.content_type, f.size_bytes, f.checksum_sha256,
f.status, f.state_version, f.upload_order, f.reconcile_required, f.reconcile_after`

type FileQueue interface {
	ScheduleUploadExpiry(context.Context, pgx.Tx, uuid.UUID, time.Time) error
	ScheduleFileDeletion(context.Context, pgx.Tx, uint, int64) error
	ScheduleFileReconcile(context.Context, pgx.Tx, uint, int64, time.Time) error
}

type StoredFileRepository struct {
	pool  *pgxpool.Pool
	queue FileQueue
}

func NewStoredFileRepository(pool *pgxpool.Pool, queue FileQueue) *StoredFileRepository {
	return &StoredFileRepository{pool: pool, queue: queue}
}

func (r *StoredFileRepository) Register(ctx context.Context, upload domain.FileUpload) (*domain.FileUpload, error) {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var actorID uint
		err := tx.QueryRow(
			ctx,
			`SELECT id 
			FROM users
			WHERE id=$1 AND disabled_at IS NULL 
			FOR SHARE`,
			upload.OwnerID,
		).Scan(&actorID)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrUnauthorized
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(
			ctx,
			`INSERT INTO file_uploads(id,owner_user_id,purpose,expected_files_count,expires_at) VALUES($1,$2,$3,$4,$5)`,
			upload.ID, upload.OwnerID, upload.Purpose, upload.ExpectedFiles, upload.ExpiresAt,
		)
		if err != nil {
			return err
		}
		for i, file := range upload.Files {
			err = tx.QueryRow(
				ctx,
				`INSERT INTO stored_files(upload_id,owner_user_id,
				purpose,storage_kind,bucket,object_key,
				filename,content_type,size_bytes,
				checksum_sha256,upload_order)
                VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) 
				RETURNING id`,
				upload.ID, upload.OwnerID, file.Purpose, file.StorageKind, file.Bucket, file.ObjectKey, file.Filename, file.ContentType, file.SizeBytes, file.Checksum, file.UploadOrder,
			).Scan(&upload.Files[i].ID)
			if err != nil {
				return err
			}
			upload.Files[i].StateVersion = 1
			upload.Files[i].Status = domain.FilePending
		}
		return r.queue.ScheduleUploadExpiry(ctx, tx, upload.ID, upload.ExpiresAt)
	})
	if err != nil {
		return nil, fmt.Errorf("register file upload: %w", classifyPostgresError(err))
	}
	return &upload, nil
}

func lockPendingUpload(ctx context.Context, tx pgx.Tx, id uuid.UUID) (uint, string, int, error) {
	var owner *uint
	var purpose, status string
	var count int
	var valid bool
	err := tx.QueryRow(
		ctx,
		`SELECT owner_user_id,purpose,status,
		expected_files_count,expires_at>clock_timestamp() 
		FROM file_uploads 
		WHERE id=$1 
		FOR UPDATE`,
		id,
	).Scan(
		&owner,
		&purpose,
		&status,
		&count,
		&valid,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, "", 0, domain.ErrUploadExpired
	}
	if err != nil {
		return 0, "", 0, err
	}
	if owner == nil || status != "pending" || !valid {
		return 0, "", 0, domain.ErrUploadExpired
	}
	return *owner, purpose, count, nil
}

func (r *StoredFileRepository) MarkUploaded(ctx context.Context, uploadID uuid.UUID, id uint) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		_, _, _, err := lockPendingUpload(ctx, tx, uploadID)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(
			ctx,
			`UPDATE stored_files 
			SET status='uploaded',uploaded_at=clock_timestamp(),
			updated_at=clock_timestamp(),state_version=state_version+1
            WHERE id=$1 AND upload_id=$2 AND status='pending'`,
			id, uploadID,
		)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return domain.ErrUploadExpired
		}
		return nil
	})
	return classifyPostgresError(err)
}

func (r *StoredFileRepository) DownloadFile(ctx context.Context, userID uint, canReadAny bool, id uint) (*domain.StoredFile, error) {
	var actorID uint
	err := r.pool.QueryRow(
		ctx,
		`SELECT id 
		FROM users 
		WHERE id=$1 AND disabled_at IS NULL`,
		userID,
	).Scan(&actorID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUnauthorized
	}
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	rows, err := r.pool.Query(
		ctx,
		`SELECT `+storedFileColumns+`, a.user_id FROM stored_files f
        JOIN mentor_application_attachments link ON link.file_id=f.id
        JOIN mentor_applications a ON a.id=link.application_id AND a.archived_at IS NULL
        WHERE f.id=$1 AND f.status='active' AND f.purpose='application_attachment'`,
		id,
	)
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	type ownedFileRow struct {
		storedFileRow
		AuthorID uint
	}
	row, err := pgx.CollectOneRow(rows, pgx.RowToStructByPos[ownedFileRow])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	if !canReadAny {
		err = domain.CheckOwner(userID, row.AuthorID)
		if err != nil {
			return nil, domain.ErrNotFound
		}
	}
	file := storedFileToDomain(row.storedFileRow)
	return &file, nil
}
