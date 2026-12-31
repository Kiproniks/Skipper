package dispute

import (
	"context"

	"skipper-backend/internal/domain"
)

type Service struct {
	repository Repository
	events     Events
}

func NewService(repository Repository, events Events) *Service {
	return &Service{
		repository: repository,
		events:     events,
	}
}

func (s *Service) OpenConsultation(ctx context.Context, userID uint, rawID string, input OpenInput) (*domain.Consultation, error) {
	if userID == 0 {
		return nil, domain.ErrUnauthorized
	}

	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}
	input = normalizeOpen(input)
	err = validateInput(input)
	if err != nil {
		return nil, err
	}
	result, err := s.repository.OpenConsultation(ctx, userID, id, input)
	if err != nil {
		return nil, err
	}
	if result.Changed {
		s.events.DisputeUpdated(result.Dispute)
	}
	return result.Consultation, nil
}

func (s *Service) OpenReview(ctx context.Context, userID uint, rawID string, input OpenInput) (*domain.Dispute, error) {
	if userID == 0 {
		return nil, domain.ErrUnauthorized
	}

	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}
	input = normalizeOpen(input)
	err = validateInput(input)
	if err != nil {
		return nil, err
	}
	result, err := s.repository.OpenReview(ctx, userID, id, input)
	if err != nil {
		return nil, err
	}
	if result.Changed {
		s.events.DisputeUpdated(result.Dispute)
	}
	return &result.Dispute, nil
}

func (s *Service) List(ctx context.Context, userID uint, admin bool, status string) ([]domain.Dispute, error) {
	if userID == 0 {
		return nil, domain.ErrUnauthorized
	}
	if admin {
		if status == "" {
			status = domain.DisputeOpen
		}
		err := disputeValidator.Var(status, "oneof=open closed")
		if err != nil {
			return nil, &domain.FieldError{
				Err: domain.ErrValidation,
				Fields: map[string]string{
					"status": "must be open or closed",
				},
			}
		}
	}
	return s.repository.List(ctx, userID, admin, status)
}

func (s *Service) Get(ctx context.Context, userID uint, canReadAny bool, rawID string) (*domain.Dispute, error) {
	if userID == 0 {
		return nil, domain.ErrUnauthorized
	}

	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}
	item, err := s.repository.Get(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	err = domain.CheckDisputeRead(*item, userID, canReadAny)
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) Update(ctx context.Context, userID uint, rawID string, input UpdateInput) (*domain.Dispute, error) {
	if userID == 0 {
		return nil, domain.ErrUnauthorized
	}

	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}
	input = normalizeUpdate(input)
	err = validateInput(input)
	if err != nil {
		return nil, err
	}
	result, err := s.repository.Update(ctx, userID, id, input)
	if err != nil {
		return nil, err
	}
	if result.Changed {
		s.events.DisputeUpdated(result.Dispute)
	}
	return &result.Dispute, nil
}
