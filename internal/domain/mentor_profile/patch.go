package profile

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"
)

func (s *Service) PatchProfile(ctx context.Context, input PatchProfileInput) (*ProfileOutput, error) {
	normalizePatchProfileInput(&input)

	err := validatePatchProfileInput(&input)
	if err != nil {
		return nil, err
	}
	contacts, err := parseContacts(input.MentorProfile.Contacts)
	if err != nil {
		return nil, err
	}

	user, err := s.users.GetByID(ctx, input.UserID)
	if errors.Is(err, domain.ErrUserNotFound) {
		return nil, domain.ErrUnauthorized
	}
	if err != nil {
		return nil, fmt.Errorf("get user for profile update: %w", err)
	}
	if user == nil || user.DisabledAt != nil {
		return nil, domain.ErrUnauthorized
	}
	if user.Role != "mentor" {
		return nil, domain.ErrForbidden
	}

	changes := patchMentorProfileToDomain(input.MentorProfile)
	changes.Contacts = contacts

	output, err := s.profileToOutput(user, nil, nil)
	if err != nil {
		return nil, err
	}

	services, err := s.services.ListActiveByUserID(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("get profile services for update: %w", err)
	}

	mentor, err := s.profiles.Update(ctx, input.UserID, changes)
	if err != nil {
		return nil, fmt.Errorf("update mentor profile: %w", err)
	}
	if mentor == nil {
		return nil, fmt.Errorf("update mentor profile returned no data")
	}

	output.MentorProfile, err = s.mentorProfileToOutput(mentor, services)
	if err != nil {
		return nil, err
	}

	return output, nil
}
