package auth

import (
	"context"
	"errors"
	"fmt"
	"skipper-backend/internal/domain"
)

func (s *Service) Login(
	ctx context.Context,
	input LoginInput,
) (LoginOutput, error) {
	normalizeLoginInput(&input)

	err := validateInput(input)
	if err != nil {
		return LoginOutput{}, fmt.Errorf("validation: %w", err)
	}

	user, err := s.users.GetByEmail(ctx, input.Email)
	if errors.Is(err, domain.ErrUserNotFound) {
		return LoginOutput{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return LoginOutput{}, fmt.Errorf("get user: %w", err)
	}

	matches, err := s.passwords.Verify(
		input.Password,
		user.PasswordHash,
	)
	if err != nil {
		return LoginOutput{}, fmt.Errorf("match password: %w", err)
	}
	if !matches {
		return LoginOutput{}, domain.ErrInvalidCredentials
	}

	accessToken, err := s.tokens.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return LoginOutput{}, fmt.Errorf("generate access token: %w", err)
	}

	refreshToken, refreshHash, err := generateRefreshToken()
	if err != nil {
		return LoginOutput{}, err
	}

	refreshExpiresAt := s.now().UTC().Add(s.refreshTTL)

	session := domain.RefreshSession{
		UserID:    user.ID,
		TokenHash: refreshHash,
		ExpiresAt: refreshExpiresAt,
		Device:    input.Device,
	}

	err = s.sessions.Create(ctx, &session, user.PasswordHash)
	if errors.Is(err, domain.ErrUnauthorized) {
		return LoginOutput{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return LoginOutput{}, fmt.Errorf("create refresh session: %w", err)
	}

	return LoginOutput{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		AccessExpiresIn:  s.accessTTL,
		RefreshExpiresAt: refreshExpiresAt,
	}, nil
}
