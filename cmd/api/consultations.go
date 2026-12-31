package main

import (
	"context"
	"log/slog"
	"time"

	"skipper-backend/internal/adapter/jobs"
	"skipper-backend/internal/domain/consultation"
	"skipper-backend/internal/domain/files"

	"github.com/jackc/pgx/v5/pgxpool"
)

func startConsultationCompletion(pool *pgxpool.Pool, service *consultation.Service, files *files.Service) (func(), error) {
	worker, err := jobs.NewWorker(pool, service, files)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	err = worker.Start(ctx)
	if err != nil {
		cancel()
		return nil, err
	}
	return func() {
		stopCtx, stopCancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer stopCancel()
		defer cancel()
		err := worker.Stop(stopCtx)
		if err != nil {
			slog.Error("stop consultation jobs", "error", err)
			cancelCtx, cancelStop := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancelStop()
			err = worker.StopAndCancel(cancelCtx)
			if err != nil {
				slog.Error("cancel background jobs", "error", err)
			}
		}
	}, nil
}
