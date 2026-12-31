package mentorservice

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"
)

func (s *Service) ArchiveService(ctx context.Context, userID uint, rawID string) error {
	if userID == 0 {
		return &domain.FieldError{
			Err:    domain.ErrValidation,
			Fields: map[string]string{"user_id": "must be a positive BIGINT ID"}}
	}

	id, err := parseServiceID(rawID)
	if err != nil {
		return err
	}

	err = s.requireMentor(ctx, userID)
	if err != nil {
		return err
	}

	err = s.services.Archive(ctx, userID, id)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.ErrServiceNotFound
	}
	if err != nil {
		return fmt.Errorf("archive mentor service: %w", err)
	}

	return nil
}
