package mentorapplication

import (
	"context"

	"skipper-backend/internal/domain"
)

func (s *Service) StartReview(ctx context.Context, reviewerID uint, rawID string) (*domain.MentorApplication, error) {
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}

	return s.applications.StartReview(ctx, id, reviewerID)
}

func (s *Service) Approve(ctx context.Context, rawID string) (*domain.MentorApplication, error) {
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}

	return s.applications.Decide(ctx, id, domain.MentorApplicationApproved, nil)
}

func (s *Service) Reject(ctx context.Context, rawID string, input RejectInput) (*domain.MentorApplication, error) {
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}

	err = validateRejectInput(input)
	if err != nil {
		return nil, err
	}

	return s.applications.Decide(ctx, id, domain.MentorApplicationRejected, input.Comment)
}
