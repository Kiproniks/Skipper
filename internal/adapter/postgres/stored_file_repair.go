package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *StoredFileRepository) Repair(ctx context.Context) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(
			ctx,
			`SELECT id 
			FROM file_uploads 
			WHERE status='pending' AND expires_at<=clock_timestamp() 
			ORDER BY expires_at 
			LIMIT 100 
			FOR UPDATE SKIP LOCKED`,
		)
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		for _, id := range ids {
			err = r.abortUpload(ctx, tx, id, true)
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return classifyPostgresError(err)
	}
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(
			ctx,
			`SELECT f.id,f.state_version,f.status FROM stored_files f WHERE (f.status='delete_pending'
            OR (f.status='deleted' AND f.reconcile_required AND f.reconcile_after<=clock_timestamp()))
            AND NOT EXISTS(SELECT 1 FROM river_job job WHERE job.kind='files.process'
                AND job.state IN ('available','pending','running','retryable','scheduled')
                AND job.args @> jsonb_build_object('file_id',f.id,'version',f.state_version,
                    'action',CASE WHEN f.status='delete_pending' THEN 'delete' ELSE 'reconcile' END))
            ORDER BY f.updated_at LIMIT 100 FOR UPDATE OF f SKIP LOCKED`,
		)
		if err != nil {
			return err
		}
		type taskRow struct {
			ID      uint
			Version int64
			Status  string
		}
		tasks, err := pgx.CollectRows(rows, pgx.RowToStructByPos[taskRow])
		if err != nil {
			return err
		}
		for _, task := range tasks {
			if task.Status == "delete_pending" {
				err = r.queue.ScheduleFileDeletion(ctx, tx, task.ID, task.Version)
			} else {
				err = r.queue.ScheduleFileReconcile(ctx, tx, task.ID, task.Version, time.Now())
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
	return classifyPostgresError(err)
}
