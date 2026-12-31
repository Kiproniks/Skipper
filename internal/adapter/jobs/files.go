package jobs

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

type FileService interface {
	Expire(context.Context, uuid.UUID) (*time.Time, error)
	Delete(context.Context, uint, int64) error
	Reconcile(context.Context, uint, int64) error
	Repair(context.Context) error
}

type FileJobArgs struct {
	Action   string    `json:"action"`
	UploadID uuid.UUID `json:"upload_id,omitempty"`
	FileID   uint      `json:"file_id,omitempty"`
	Version  int64     `json:"version,omitempty"`
}

func (FileJobArgs) Kind() string {
	return "files.process"
}

func (q *Queue) ScheduleUploadExpiry(ctx context.Context, tx pgx.Tx, id uuid.UUID, due time.Time) error {
	return q.scheduleFile(ctx, tx, FileJobArgs{Action: "expire", UploadID: id}, due)
}

func (q *Queue) ScheduleFileDeletion(ctx context.Context, tx pgx.Tx, id uint, version int64) error {
	return q.scheduleFile(ctx, tx, FileJobArgs{Action: "delete", FileID: id, Version: version}, time.Now())
}

func (q *Queue) ScheduleFileReconcile(ctx context.Context, tx pgx.Tx, id uint, version int64, due time.Time) error {
	return q.scheduleFile(ctx, tx, FileJobArgs{Action: "reconcile", FileID: id, Version: version}, due)
}

func (q *Queue) scheduleFile(ctx context.Context, tx pgx.Tx, args FileJobArgs, due time.Time) error {
	_, err := q.client.InsertTx(ctx, tx, args, &river.InsertOpts{
		Queue:       "files",
		ScheduledAt: due,
		UniqueOpts: river.UniqueOpts{
			ByArgs: true,
			ByState: []rivertype.JobState{
				rivertype.JobStateAvailable,
				rivertype.JobStatePending,
				rivertype.JobStateRunning,
				rivertype.JobStateRetryable,
				rivertype.JobStateScheduled,
			},
		},
	})
	return err
}

type fileWorker struct {
	river.WorkerDefaults[FileJobArgs]
	service FileService
}

func (w *fileWorker) Timeout(*river.Job[FileJobArgs]) time.Duration {
	return 45 * time.Second
}

func (w *fileWorker) Work(ctx context.Context, job *river.Job[FileJobArgs]) error {
	switch job.Args.Action {
	case "expire":
		due, err := w.service.Expire(ctx, job.Args.UploadID)
		if err != nil {
			return err
		}
		if due != nil {
			return river.JobSnooze(max(time.Until(*due), time.Second))
		}
		return nil
	case "delete":
		return w.service.Delete(ctx, job.Args.FileID, job.Args.Version)
	case "reconcile":
		return w.service.Reconcile(ctx, job.Args.FileID, job.Args.Version)
	case "repair":
		return w.service.Repair(ctx)
	default:
		return fmt.Errorf("unknown file job action %q", job.Args.Action)
	}
}
