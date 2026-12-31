package consultation

import (
	"context"
	"fmt"
	"time"
)

func (s *Service) CompleteIfDue(ctx context.Context, id uint, awaitingSince time.Time) (*time.Time, error) {
	next, err := s.consultations.CompleteIfDue(ctx, id, awaitingSince)
	if err != nil {
		return nil, fmt.Errorf("complete consultation: %w", err)
	}
	return next, nil
}
