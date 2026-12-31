package notification

import (
	"context"

	"skipper-backend/internal/domain"
)

type Service struct {
	notifications Repository
	events        Events
}

func NewService(notifications Repository, events Events) *Service {
	return &Service{
		notifications: notifications,
		events:        events,
	}
}

func (s *Service) List(ctx context.Context, userID uint, isRead *string) (*domain.NotificationList, error) {
	var filter *bool
	if isRead != nil {
		if *isRead != "true" && *isRead != "false" {
			return nil, &domain.FieldError{
				Err:    domain.ErrValidation,
				Fields: map[string]string{"is_read": "must be true or false"},
			}
		}
		value := *isRead == "true"
		filter = &value
	}
	return s.notifications.List(ctx, userID, filter)
}

func (s *Service) SetReadByID(ctx context.Context, userID uint, rawID string, isRead *bool) (*domain.NotificationReadResult, error) {
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}
	value := int64(id)
	return s.SetRead(ctx, userID, ReadInput{
		ID:     &value,
		IsRead: isRead,
	})
}

func (s *Service) SetRead(ctx context.Context, userID uint, input ReadInput) (*domain.NotificationReadResult, error) {
	err := validateCommand(input)
	if err != nil {
		return nil, err
	}
	result, changed, err := s.notifications.SetRead(ctx, userID, uint(*input.ID), *input.IsRead)
	if err != nil {
		return nil, err
	}
	if changed {
		s.events.NotificationUpdated(userID, *result)
	}
	return result, nil
}

func (s *Service) DeleteByID(ctx context.Context, userID uint, rawID string) (*domain.NotificationDeleteResult, error) {
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}
	return s.delete(ctx, userID, id)
}

func (s *Service) Delete(ctx context.Context, userID uint, input DeleteInput) (*domain.NotificationDeleteResult, error) {
	err := validateCommand(input)
	if err != nil {
		return nil, err
	}
	return s.delete(ctx, userID, uint(*input.ID))
}

func (s *Service) delete(ctx context.Context, userID, id uint) (*domain.NotificationDeleteResult, error) {
	result, err := s.notifications.Delete(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	s.events.NotificationDeleted(userID, *result)
	return result, nil
}
