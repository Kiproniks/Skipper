package helprequest

import (
	"context"
	"fmt"

	"skipper-backend/internal/domain"
)

func (s *Service) Create(ctx context.Context, input CreateInput) (*HelpRequestOutput, error) {
	normalizeCreateInput(&input)
	err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}
	deadline, err := parseHelpRequestDeadline(input.Deadline)
	if err != nil {
		return nil, err
	}
	item, err := s.requests.Create(ctx, createToDomain(input, deadline))
	if err != nil {
		return nil, fmt.Errorf("create help request: %w", err)
	}
	return helpRequestToOutput(*item, s.avatarsURL)
}

func (s *Service) Patch(ctx context.Context, input PatchInput) (*HelpRequestOutput, error) {
	normalizePatchInput(&input)
	id, err := domain.ParseBigIntID(input.ID)
	if err != nil {
		return nil, err
	}
	err = validatePatchInput(input)
	if err != nil {
		return nil, err
	}
	deadline, err := parseHelpRequestDeadline(input.Deadline)
	if err != nil {
		return nil, err
	}
	item, err := s.requests.Update(ctx, input.UserID, id, patchToChanges(input, deadline))
	if err != nil {
		return nil, fmt.Errorf("update help request: %w", err)
	}
	return helpRequestToOutput(*item, s.avatarsURL)
}

func (s *Service) Delete(ctx context.Context, userID uint, rawID string) error {
	if userID == 0 {
		return domain.ErrUnauthorized
	}
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return err
	}
	err = s.requests.Delete(ctx, userID, id)
	if err != nil {
		return fmt.Errorf("delete help request: %w", err)
	}
	return nil
}
