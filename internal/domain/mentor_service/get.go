package mentorservice

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"
)

func (s *Service) GetService(ctx context.Context, rawID string) (*ServiceOutput, error) {
	id, err := parseServiceID(rawID)
	if err != nil {
		return nil, err
	}

	service, err := s.services.GetByID(ctx, id)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.ErrServiceNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get mentor service: %w", err)
	}
	if service == nil || !service.IsActive || service.ArchivedAt != nil {
		return nil, domain.ErrServiceNotFound
	}

	return serviceToOutput(service), nil
}

func (s *Service) ListServices(ctx context.Context, userID uint) (*ServicesOutput, error) {
	if userID == 0 {
		return nil, &domain.FieldError{Err: domain.ErrValidation, Fields: map[string]string{"user_id": "must be a positive BIGINT ID"}}
	}

	services, err := s.services.ListByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list mentor services: %w", err)
	}

	output := &ServicesOutput{Services: make([]ServiceOutput, len(services))}
	for i := range services {
		output.Services[i] = *serviceToOutput(&services[i])
	}

	return output, nil
}
