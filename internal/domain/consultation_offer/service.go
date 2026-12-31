package consultationoffer

import (
	"context"
	"fmt"
	"time"

	"skipper-backend/internal/domain"
)

type Service struct {
	offers Repository
	events Events
	wake   chan struct{}
	now    func() time.Time
}

func NewService(offers Repository, events Events) *Service {
	return &Service{
		offers: offers,
		events: events,
		wake:   make(chan struct{}, 1),
		now:    time.Now,
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*domain.ConsultationOffer, error) {
	startsAt, err := normalizeCreateInput(&input)
	if err != nil {
		return nil, err
	}
	err = validateCreateInput(input, startsAt, s.now())
	if err != nil {
		return nil, err
	}
	result, err := s.offers.Create(ctx, createToDomain(input, startsAt))
	if err != nil {
		return nil, fmt.Errorf("create consultation offer: %w", err)
	}
	return s.finishMutation(result)
}

func (s *Service) List(ctx context.Context, userID uint) ([]domain.ConsultationOffer, error) {
	if userID == 0 {
		return nil, domain.ErrUnauthorized
	}
	offers, err := s.offers.List(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list consultation offers: %w", err)
	}
	return offers, nil
}

func (s *Service) Get(ctx context.Context, rawID string, userID uint) (*domain.ConsultationOffer, error) {
	if userID == 0 {
		return nil, domain.ErrUnauthorized
	}
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}
	offer, err := s.offers.Get(ctx, id, userID)
	if err != nil {
		return nil, fmt.Errorf("get consultation offer: %w", err)
	}
	if offer == nil {
		return nil, domain.ErrNotFound
	}
	if offer.MentorID != userID {
		err = domain.CheckOwner(userID, offer.MenteeID)
		if err != nil {
			return nil, err
		}
	}
	return offer, nil
}

func (s *Service) Accept(ctx context.Context, rawID string, userID uint) (*domain.ConsultationOffer, error) {
	if userID == 0 {
		return nil, domain.ErrUnauthorized
	}
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}
	result, err := s.offers.Accept(ctx, id, userID)
	if err != nil {
		return nil, fmt.Errorf("accept consultation offer: %w", err)
	}
	return s.finishMutation(result)
}

func (s *Service) Reject(ctx context.Context, rawID string, userID uint) (*domain.ConsultationOffer, error) {
	if userID == 0 {
		return nil, domain.ErrUnauthorized
	}
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}
	result, err := s.offers.Reject(ctx, id, userID)
	if err != nil {
		return nil, fmt.Errorf("reject consultation offer: %w", err)
	}
	return s.finishMutation(result)
}

func (s *Service) finishMutation(result *domain.ConsultationOfferResult) (*domain.ConsultationOffer, error) {
	if result == nil {
		return nil, domain.ErrNotFound
	}
	for _, offer := range result.Expired {
		s.publishUpdate(offer)
	}
	if result.Updated && result.Offer != nil {
		s.publishUpdate(*result.Offer)
	}
	if result.Message != nil && result.Offer != nil {
		if result.RestoredUserID != nil {
			s.events.ChatRestored(*result.RestoredUserID, result.Offer.ChatID)
		}
		s.events.MessageCreated([]uint{result.Offer.MentorID, result.Offer.MenteeID}, *result.Message)
	}
	select {
	case s.wake <- struct{}{}:
	default:
	}
	switch result.Outcome {
	case domain.OfferOutcomePendingExists:
		return nil, domain.ErrConsultationOfferConflict
	case domain.OfferOutcomeUnavailable:
		return nil, domain.ErrOfferUnavailable
	case domain.OfferOutcomeInvalidState:
		return nil, domain.ErrInvalidState
	}
	if result.Offer == nil {
		return nil, domain.ErrNotFound
	}
	return result.Offer, nil
}

func (s *Service) publishUpdate(offer domain.ConsultationOffer) {
	s.events.ProposalUpdated([]uint{offer.MentorID, offer.MenteeID}, offer)
}
