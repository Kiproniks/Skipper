package auth

import (
	"context"
	"errors"
	"fmt"
	"skipper-backend/internal/domain"
)

func (s *Service) Refresh(
	ctx context.Context,
	token string,
) (TokenOutput, error) {
	if token == "" {
		return TokenOutput{}, domain.ErrInvalidRefreshToken
	}

	oldHash := hashRefreshToken(token)

	session, err := s.sessions.GetByHash(ctx, oldHash)
	if errors.Is(err, domain.ErrNotFound) {
		return TokenOutput{}, domain.ErrInvalidRefreshToken
	}
	if err != nil {
		return TokenOutput{}, fmt.Errorf("get refresh session: %w", err)
	}
	if !session.ExpiresAt.After(s.now().UTC()) {
		return TokenOutput{}, domain.ErrInvalidRefreshToken
	}

	user, err := s.users.GetByID(ctx, session.UserID)
	if errors.Is(err, domain.ErrUserNotFound) {
		return TokenOutput{}, domain.ErrInvalidRefreshToken
	}
	if err != nil {
		return TokenOutput{}, fmt.Errorf("get refresh user: %w", err)
	}

	accessToken, err := s.tokens.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return TokenOutput{}, fmt.Errorf("generate access token: %w", err)
	}

	refreshToken, refreshHash, err := generateRefreshToken()
	if err != nil {
		return TokenOutput{}, err
	}

	now := s.now().UTC()
	expiresAt := now.Add(s.refreshTTL)

	_, err = s.sessions.Rotate(
		ctx,
		oldHash,
		refreshHash,
		expiresAt,
		now,
	)
	if err != nil {
		return TokenOutput{}, fmt.Errorf("rotate refresh session: %w", err)
	}

	return TokenOutput{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		AccessExpiresIn:  s.accessTTL,
		RefreshExpiresAt: expiresAt,
	}, nil
}
