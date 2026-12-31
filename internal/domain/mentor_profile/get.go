package profile

import (
	"context"
	"fmt"

	"skipper-backend/internal/domain"
)

func (s *Service) GetProfile(ctx context.Context, rawID string) (*ProfileOutput, error) {
	userID, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}

	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get profile user: %w", err)
	}
	if user == nil {
		return nil, domain.ErrUserNotFound
	}

	var mentor *domain.MentorProfile
	var services []domain.MentorService
	if user.Role == "mentor" {
		mentor, err = s.profiles.GetByUserID(ctx, user.ID)
		if err != nil {
			return nil, fmt.Errorf("get mentor profile: %w", err)
		}
		if mentor == nil {
			return nil, fmt.Errorf("get mentor profile: %w", domain.ErrNotFound)
		}
		services, err = s.services.ListActiveByUserID(ctx, user.ID)
		if err != nil {
			return nil, fmt.Errorf("get profile services: %w", err)
		}
	}

	return s.profileToOutput(user, mentor, services)
}
