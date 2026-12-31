package auth

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"
)

func (s *Service) ChangePassword(ctx context.Context, input ChangePasswordInput) error {
	err := validateInput(input)
	if err != nil {
		return err
	}

	user, err := s.users.GetByID(ctx, input.UserID)
	if errors.Is(err, domain.ErrUserNotFound) {
		return domain.ErrUnauthorized
	}
	if err != nil {
		return fmt.Errorf("get user for password change: %w", err)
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
	newHash, err := s.passwords.Hash(input.NewPassword)
	if err != nil {
		return fmt.Errorf("hash new password: %w", err)
	}

	sessionIDs, err := s.users.ChangePassword(ctx, user.ID, user.PasswordHash, newHash)
	if err != nil {
		return fmt.Errorf("change password: %w", err)
	}
	for _, sessionID := range sessionIDs {
		s.connections.CloseSession(sessionID)
	}
	return nil
}
