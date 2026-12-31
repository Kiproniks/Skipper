package consultation

import (
	"context"
	"fmt"
)

func (s *Service) Progress(ctx context.Context, input ProgressInput) (*ConsultationOutput, error) {
	id, err := validateActionInput(input.ID, input.UserID)
	if err != nil {
		return nil, err
	}
	err = validateProgressInput(input)
	if err != nil {
		return nil, err
	}

	item, err := s.consultations.Progress(ctx, id, input.UserID, *input.CompletedSessionsCount)
	if err != nil {
		return nil, fmt.Errorf("update consultation progress: %w", err)
	}
	return s.finishAction(item, input.UserID)
}
