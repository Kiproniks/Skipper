package consultation

import (
	"context"
	"fmt"

	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/dispute"
)

type Service struct {
	consultations Repository
	disputes      *dispute.Service
}

func NewService(consultations Repository, disputes *dispute.Service) *Service {
	return &Service{
		consultations: consultations,
		disputes:      disputes,
	}
}

func (s *Service) List(ctx context.Context, userID uint) ([]ConsultationOutput, error) {
	if userID == 0 {
		return nil, domain.ErrUnauthorized
	}

	items, err := s.consultations.List(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list consultations: %w", err)
	}

	output := make([]ConsultationOutput, len(items))
	for i, item := range items {
		output[i] = consultationToOutput(item, userID)
	}

	return output, nil
}

func (s *Service) Get(ctx context.Context, rawID string, userID uint) (*ConsultationOutput, error) {
	if userID == 0 {
		return nil, domain.ErrUnauthorized
	}

	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}

	item, err := s.consultations.Get(ctx, id, userID)
	if err != nil {
		return nil, fmt.Errorf("get consultation: %w", err)
	}
	if item == nil {
		return nil, domain.ErrNotFound
	}
	if item.Offer.MentorID != userID {
		err = domain.CheckOwner(userID, item.Offer.MenteeID)
		if err != nil {
			return nil, err
		}
	}

	output := consultationToOutput(*item, userID)
	return &output, nil
}

func (s *Service) OpenDispute(ctx context.Context, userID uint, id string, input dispute.OpenInput) (*ConsultationOutput, error) {
	item, err := s.disputes.OpenConsultation(ctx, userID, id, input)
	if err != nil {
		return nil, err
	}
	return s.finishAction(item, userID)
}
