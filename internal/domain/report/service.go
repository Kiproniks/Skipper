package report

import (
	"context"
	"slices"
	"strings"

	"skipper-backend/internal/domain"
)

type Service struct {
	reports Repository
	events  Events
}

func NewService(reports Repository, events Events) *Service {
	return &Service{
		reports: reports,
		events:  events,
	}
}

func (s *Service) Create(ctx context.Context, userID uint, input CreateInput) (*domain.Report, error) {
	input.Reason = strings.TrimSpace(input.Reason)
	err := validateInput(input)
	if err != nil {
		return nil, err
	}
	if input.TargetType == domain.ReportArticle {
		return nil, domain.ErrNotFound
	}
	return s.reports.Create(ctx, domain.Report{
		ReporterID: userID,
		TargetType: input.TargetType,
		TargetID:   uint(*input.TargetID),
		Reason:     input.Reason,
	})
}

func (s *Service) ListOwn(ctx context.Context, userID uint) ([]domain.Report, error) {
	return s.reports.ListOwn(ctx, userID)
}

func (s *Service) GetOwn(ctx context.Context, userID uint, rawID string) (*domain.Report, error) {
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}
	return s.reports.GetOwn(ctx, userID, id)
}

func (s *Service) ListAdmin(ctx context.Context, filter AdminFilter) ([]domain.Report, error) {
	err := validateInput(filter)
	if err != nil {
		return nil, err
	}
	return s.reports.ListAdmin(ctx, filter)
}

func (s *Service) GetAdmin(ctx context.Context, rawID string) (*domain.Report, error) {
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}
	return s.reports.GetAdmin(ctx, id)
}

func (s *Service) Update(ctx context.Context, adminID uint, rawID string, input UpdateInput) (*domain.Report, error) {
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}
	if input.Decision != nil {
		decision := *input.Decision
		decision.Comment = strings.TrimSpace(decision.Comment)
		input.Decision = &decision
	}
	err = validateInput(input)
	if err != nil {
		return nil, err
	}

	update := domain.ReportUpdate{
		Status: input.Status,
	}
	if input.Decision != nil {
		fields := slices.Clone(input.Decision.Fields)
		slices.Sort(fields)
		update.Decision = &domain.ReportDecision{
			Action:  input.Decision.Action,
			Comment: input.Decision.Comment,
			Fields:  fields,
		}
	}
	result, err := s.reports.Update(ctx, adminID, id, update)
	if err != nil {
		return nil, err
	}
	for _, delivery := range result.Notifications {
		s.events.NotificationCreated(delivery.UserID, delivery.Result)
	}
	return &result.Report, nil
}
