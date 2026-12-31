package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"skipper-backend/config"
	"syscall"
	"time"

	httpcontroller "skipper-backend/internal/controller/http"

	"github.com/joho/godotenv"
)

func main() {
	err := run()
	if err != nil {
		log.Fatal(err)
	}
}

func run() error {
	appCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// Cfg init
	godotenv.Load()
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Storage Init
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	storage, err := initStorage(ctx, cfg)
	if err != nil {
		return fmt.Errorf("init storage: %w", err)
	}
	defer storage.postgres.pool.Close()

	// Services Init
	services, err := initServices(ctx, cfg, storage)
	if err != nil {
		return fmt.Errorf("init services: %w", err)
	}
	defer services.connections.Close()

	// Http layer Init
	router := initHttp(services, storage, cfg.HTTP)
	stopTicketCleanup := startWebSocketTicketCleanup(services.auth)
	defer stopTicketCleanup()
	stopOfferExpiration := startConsultationOfferExpiration(services.consultationOffers)
	defer stopOfferExpiration()
	stopCompletion, err := startConsultationCompletion(storage.postgres.pool, services.consultations, services.files)
	if err != nil {
		return fmt.Errorf("start consultation jobs: %w", err)
	}
	defer stopCompletion()

	return httpcontroller.StartServer(appCtx, router, ":8001")
}
