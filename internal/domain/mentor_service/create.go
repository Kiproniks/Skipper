package mentorservice

import (
	"context"
	"fmt"
)

func (s *Service) CreateService(ctx context.Context, input CreateServiceInput) (*ServiceOutput, error) {
	normalizeCreateServiceInput(&input)

	err := validateCreateServiceInput(&input)
	if err != nil {
		return nil, err
	}

	err = s.requireMentor(ctx, input.UserID)
	if err != nil {
		return nil, err
	}

	service, err := s.services.Create(ctx, createServiceToDomain(&input))
	if err != nil {
		return nil, fmt.Errorf("create mentor service: %w", err)
	}
	if service == nil {
		return nil, fmt.Errorf("create mentor service returned no data")
	}

	return serviceToOutput(service), nil
}
