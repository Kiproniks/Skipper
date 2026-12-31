package user

import (
	"context"

	"skipper-backend/internal/domain"
)

func (s *Service) GrantAdminRole(ctx context.Context, actorID uint, rawTargetID string) error {
	targetID, err := domain.ParseBigIntID(rawTargetID)
	if err != nil {
		return err
	}

	return s.users.GrantAdminRole(ctx, actorID, targetID)
}
