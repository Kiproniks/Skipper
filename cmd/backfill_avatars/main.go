package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"skipper-backend/config"
	"skipper-backend/internal/adapter/jobs"
	"skipper-backend/internal/adapter/postgres"

	"github.com/joho/godotenv"
)

func main() {
	err := run()
	if err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	_ = godotenv.Load()
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	pool, err := postgres.Open(ctx, postgres.Config(cfg.Postgres))
	if err != nil {
		return err
	}
	defer pool.Close()
	queue, err := jobs.NewQueue(pool)
	if err != nil {
		return err
	}
	files := postgres.NewStoredFileRepository(pool, queue)
	err = files.BackfillAvatars(ctx, cfg.S3.AvatarsName)
	if err != nil {
		return fmt.Errorf("backfill avatars: %w", err)
	}
	log.Print("Avatar registry backfill completed")
	return nil
}
