package main

import (
	"context"

	consultationoffer "skipper-backend/internal/domain/consultation_offer"
)

func startConsultationOfferExpiration(service *consultationoffer.Service) func() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); service.RunExpiration(ctx) }()
	return func() { cancel(); <-done }
}
