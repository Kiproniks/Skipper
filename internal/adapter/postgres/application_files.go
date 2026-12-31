package postgres

import (
	"context"

	"skipper-backend/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *StoredFileRepository) attachApplication(ctx context.Context, tx pgx.Tx, userID, applicationID uint, uploadID uuid.UUID) error {
	owner, purpose, expected, err := lockPendingUpload(ctx, tx, uploadID)
	if err != nil {
		return err
	}
	if owner != userID || purpose != domain.FileApplication {
		return domain.ErrForbidden
	}

	rows, err := tx.Query(
		ctx,
		`SELECT `+storedFileColumns+` 
		FROM stored_files f 
		WHERE upload_id=$1 
		ORDER BY f.id 
		FOR UPDATE`,
		uploadID,
	)
	if err != nil {
		return err
	}

	files, err := pgx.CollectRows(rows, pgx.RowToStructByPos[storedFileRow])
	if err != nil {
		return err
	}
	if len(files) != expected {
		return domain.ErrUploadExpired
	}

	var count, next int
	err = tx.QueryRow(
		ctx,
		`SELECT count(*),
		COALESCE(max(sort_order),-1)+1 
		FROM mentor_application_attachments 
		WHERE application_id=$1`,
		applicationID,
	).Scan(
		&count,
		&next,
	)
	if err != nil {
		return err
	}
	if count+len(files) > 5 {
		return &domain.FieldError{Err: domain.ErrValidation, Fields: map[string]string{"files": "application must contain at most 5 attachments"}}
	}

	for i, file := range files {
		if file.Status != domain.FileUploaded || file.OwnerID == nil || *file.OwnerID != userID || file.Purpose != domain.FileApplication || file.StorageKind != domain.FilePrivate {
			return domain.ErrUploadExpired
		}
		_, err = tx.Exec(
			ctx,
			`INSERT INTO mentor_application_attachments(application_id,file_id,sort_order) 
			VALUES($1,$2,$3)`,
			applicationID, file.ID, next+i,
		)
		if err != nil {
			return err
		}
		_, err = tx.Exec(
			ctx,
			`UPDATE stored_files 
			SET status='active',state_version=state_version+1,updated_at=clock_timestamp() 
			WHERE id=$1`,
			file.ID,
		)
		if err != nil {
			return err
		}
	}
	_, err = tx.Exec(
		ctx,
		`UPDATE file_uploads 
		SET status='committed',completed_at=clock_timestamp()
		WHERE id=$1`,
		uploadID,
	)
	return err
}

func (r *StoredFileRepository) detachApplication(ctx context.Context, tx pgx.Tx, applicationID uint, ids []uint, all bool) error {
	rows, err := tx.Query(
		ctx,
		`SELECT f.id 
		FROM stored_files f 
		JOIN mentor_application_attachments link ON link.file_id=f.id
        WHERE link.application_id=$1 
		AND ($3::boolean OR f.id=ANY($2::bigint[])) 
		ORDER BY f.id FOR UPDATE OF f`,
		applicationID, ids, all,
	)
	if err != nil {
		return err
	}
	selected, err := pgx.CollectRows(rows, pgx.RowTo[uint])
	if err != nil {
		return err
	}
	if !all && len(selected) != len(ids) {
		return &domain.FieldError{
			Err:    domain.ErrValidation,
			Fields: map[string]string{"remove_attachment_ids": "must reference attachments of this application"},
		}
	}
	for _, id := range selected {
		_, err = tx.Exec(
			ctx,
			`DELETE FROM mentor_application_attachments 
			WHERE application_id=$1 
			AND file_id=$2`,
			applicationID, id,
		)
		if err != nil {
			return err
		}

		err = r.markFileForDeletion(ctx, tx, id)
		if err != nil {
			return err
		}
	}

	return nil
}
