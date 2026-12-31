package consultation

import (
	"context"
	"fmt"
)

func (s *Service) Cancel(ctx context.Context, input CancelInput) (*ConsultationOutput, error) {
	normalizeCancelInput(&input)

	id, err := validateActionInput(input.ID, input.UserID)
	if err != nil {
		return nil, err
	}

	err = validateCancelInput(input)
	if err != nil {
		return nil, err
	}

	item, err := s.consultations.Cancel(ctx, id, input.UserID, input.Reason)
	if err != nil {
		return nil, fmt.Errorf("cancel consultation: %w", err)
	}

	return s.finishAction(item, input.UserID)
}
