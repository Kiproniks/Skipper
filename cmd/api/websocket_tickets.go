package main

import (
	"context"
	"log/slog"
	"time"

	domainauth "skipper-backend/internal/domain/auth"
)

func startWebSocketTicketCleanup(service *domainauth.Service) func() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go func() {
		defer close(done)
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()

		for {
			cleanupCtx, stopCleanup := context.WithTimeout(ctx, 5*time.Second)
			err := service.CleanupWebSocketTickets(cleanupCtx)
			stopCleanup()
			if err != nil && ctx.Err() == nil {
				slog.Error("cleanup websocket tickets", "error", err)
			}

			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()

	return func() {
		cancel()
		<-done
	}
}
