package consultationoffer

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

func (s *Service) Expire(ctx context.Context) error {
	offers, err := s.offers.Expire(ctx, 100)
	for _, offer := range offers {
		s.publishUpdate(offer)
	}
	if err != nil {
		return fmt.Errorf("expire consultation offers: %w", err)
	}
	return nil
}

func (s *Service) RunExpiration(ctx context.Context) {
	for {
		callCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := s.Expire(callCtx)
		cancel()
		delay := 30 * time.Second
		if err == nil {
			callCtx, cancel = context.WithTimeout(ctx, 5*time.Second)
			next, nextErr := s.offers.NextExpiration(callCtx)
			cancel()
			err = nextErr
			if next != nil {
				until := time.Until(*next)
				if until <= 0 {
					until = 100 * time.Millisecond
				}
				delay = min(delay, until)
			}
		}
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			slog.Error("process consultation offer expiration", "error", err)
			delay = time.Second
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-s.wake:
			timer.Stop()
		case <-timer.C:
		}
	}
}
