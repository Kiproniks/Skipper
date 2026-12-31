package mentorservice

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"
)

func (s *Service) PatchService(ctx context.Context, input PatchServiceInput) (*ServiceOutput, error) {
	id, err := parseServiceID(input.ID)
	if err != nil {
		return nil, err
	}

	normalizePatchServiceInput(&input)

	err = validatePatchServiceInput(&input)
	if err != nil {
		return nil, err
	}

	err = s.requireMentor(ctx, input.UserID)
	if err != nil {
		return nil, err
	}

	service, err := s.services.Update(ctx, input.UserID, id, patchServiceToDomain(&input))
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.ErrServiceNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update mentor service: %w", err)
	}
	if service == nil {
		return nil, fmt.Errorf("update mentor service returned no data")
	}

	return serviceToOutput(service), nil
}
