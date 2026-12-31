package user

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"
)

func (s *Service) GetUserInfo(ctx context.Context, userID uint) (*UserOutput, error) {
	if userID == 0 {
		return nil, fmt.Errorf("invalid user ID: %w", domain.ErrValidation)
	}

	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get current user: %w", err)
	}
	if user == nil {
		return nil, domain.ErrUserNotFound
	}

	output, err := s.userToOutput(user)
	if err != nil {
		return nil, err
	}

	return output, nil
}

func (s *Service) PatchUserInfo(ctx context.Context, input PatchUserInput) (*UserOutput, error) {
	normalizePatchUserInput(&input)

	err := validatePatchUserInput(&input)
	if err != nil {
		return nil, err
	}

	changes := domain.UserChanges{
		Name:          input.Name,
		LastName:      input.LastName,
		PhoneNumber:   input.PhoneNumber,
		PhoneProvided: input.phoneNumberProvided,
	}
	user, err := s.users.UpdateUser(ctx, input.ID, changes)
	if err != nil {
		return nil, err
	}

	output, err := s.userToOutput(user)
	if err != nil {
		return nil, err
	}

	return output, nil
}

func (s *Service) DeleteUser(ctx context.Context, input DeleteUserInput) error {
	err := validateDeleteUserInput(&input)
	if err != nil {
		return err
	}

	user, err := s.users.GetByID(ctx, input.UserID)
	if errors.Is(err, domain.ErrUserNotFound) {
		return domain.ErrUnauthorized
	}
	if err != nil {
		return fmt.Errorf("get user for account deletion: %w", err)
	}
	if user == nil || user.DisabledAt != nil {
		return domain.ErrUnauthorized
	}

	matches, err := s.passwords.Verify(input.CurrentPassword, user.PasswordHash)
	if err != nil {
		return fmt.Errorf("verify current password: %w", err)
	}
	if !matches {
		return domain.ErrInvalidCurrentPassword
	}

	err = s.users.DeleteUser(ctx, user.ID, user.PasswordHash)
	if err != nil {
		return fmt.Errorf("disable user account: %w", err)
	}
	s.connections.CloseUser(user.ID)
	return nil
}
