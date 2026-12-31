package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
)

const consultationQueue = "consultations"

type CompletionService interface {
	CompleteIfDue(ctx context.Context, id uint, awaitingSince time.Time) (*time.Time, error)
}

type ConsultationCompletionArgs struct {
	ConsultationID uint      `json:"consultation_id"`
	AwaitingSince  time.Time `json:"awaiting_since"`
}

func (ConsultationCompletionArgs) Kind() string {
	return "consultation.complete"
}

type Queue struct {
	client *river.Client[pgx.Tx]
}

func NewQueue(pool *pgxpool.Pool) (*Queue, error) {
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{Logger: slog.Default()})
	if err != nil {
		return nil, err
	}
	return &Queue{client: client}, nil
}

func (q *Queue) ScheduleCompletion(ctx context.Context, tx pgx.Tx, id uint, awaitingSince time.Time) error {
	_, err := q.client.InsertTx(ctx, tx, ConsultationCompletionArgs{
		ConsultationID: id,
		AwaitingSince:  awaitingSince.UTC(),
	}, &river.InsertOpts{
		Queue:       consultationQueue,
		ScheduledAt: awaitingSince.Add(24 * time.Hour),
		UniqueOpts:  river.UniqueOpts{ByArgs: true},
	})
	return err
}

type consultationCompletionWorker struct {
	river.WorkerDefaults[ConsultationCompletionArgs]
	service CompletionService
}

func NewWorker(pool *pgxpool.Pool, service CompletionService, files FileService) (*river.Client[pgx.Tx], error) {
	workers := river.NewWorkers()
	river.AddWorker(workers, &consultationCompletionWorker{service: service})
	river.AddWorker(workers, &fileWorker{service: files})
	return river.NewClient(riverpgxv5.New(pool), &river.Config{
		Logger: slog.Default(),
		Queues: map[string]river.QueueConfig{consultationQueue: {MaxWorkers: 4}, "files": {MaxWorkers: 4}},
		PeriodicJobs: []*river.PeriodicJob{river.NewPeriodicJob(river.PeriodicInterval(10*time.Minute), func() (river.JobArgs, *river.InsertOpts) {
			return FileJobArgs{Action: "repair"}, &river.InsertOpts{Queue: "files"}
		}, &river.PeriodicJobOpts{RunOnStart: true})},
		Workers:    workers,
		JobTimeout: 30 * time.Second,
	})
}

func (w *consultationCompletionWorker) Work(ctx context.Context, job *river.Job[ConsultationCompletionArgs]) error {
	next, err := w.service.CompleteIfDue(ctx, job.Args.ConsultationID, job.Args.AwaitingSince)
	if err != nil {
		return err
	}
	if next != nil {
		return river.JobSnooze(max(time.Until(*next), time.Second))
	}
	return nil
}
