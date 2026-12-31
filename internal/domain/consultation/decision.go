package consultation

import (
	"context"
	"fmt"

	"skipper-backend/internal/domain"
)

func (s *Service) Conduct(ctx context.Context, rawID string, userID uint) (*ConsultationOutput, error) {
	id, err := validateActionInput(rawID, userID)
	if err != nil {
		return nil, err
	}

	item, err := s.consultations.Conduct(ctx, id, userID)
	if err != nil {
		return nil, fmt.Errorf("conduct consultation: %w", err)
	}

	return s.finishAction(item, userID)
}

func (s *Service) Confirm(ctx context.Context, rawID string, userID uint) (*ConsultationOutput, error) {
	id, err := validateActionInput(rawID, userID)
	if err != nil {
		return nil, err
	}

	item, err := s.consultations.Confirm(ctx, id, userID)
	if err != nil {
		return nil, fmt.Errorf("confirm consultation: %w", err)
	}

	return s.finishAction(item, userID)
}

func (s *Service) finishAction(item *domain.Consultation, userID uint) (*ConsultationOutput, error) {
	if item == nil {
		return nil, domain.ErrNotFound
	}

	output := consultationToOutput(*item, userID)

	return &output, nil
}
