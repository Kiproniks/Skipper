package mentorservice

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"
)

type Service struct {
	users    UserRepository
	services MentorServiceRepository
}

func NewService(userRepo UserRepository, serviceRepo MentorServiceRepository) *Service {
	return &Service{users: userRepo, services: serviceRepo}
}

func (s *Service) requireMentor(ctx context.Context, userID uint) error {
	user, err := s.users.GetByID(ctx, userID)
	if errors.Is(err, domain.ErrUserNotFound) {
		return domain.ErrUnauthorized
	}
	if err != nil {
		return fmt.Errorf("get mentor account: %w", err)
	}
	if user == nil || user.DisabledAt != nil {
		return domain.ErrUnauthorized
	}
	if user.Role != "mentor" {
		return domain.ErrForbidden
	}
	return nil
}
