package user

import (
	"context"
	"fmt"

	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/files"
	"skipper-backend/pkg/links"
)

func (s *Service) SetAvatar(ctx context.Context, input *AvatarInput) (string, error) {
	err := validateAvatarInput(input)
	if err != nil {
		return "", err
	}
	upload, err := s.files.Upload(ctx, input.UserID, domain.FileAvatar, []files.Input{{Filename: "avatar", Body: input.Body}})
	if err != nil {
		return "", err
	}
	avatarURL, err := links.GetObjectLink(s.s3DomainName, upload.Files[0].ObjectKey)
	if err != nil {
		s.files.Abort(ctx, upload.ID)
		return "", fmt.Errorf("generate avatar link: %w", err)
	}
	err = s.users.SetAvatar(ctx, input.UserID, upload.ID)
	if err != nil {
		s.files.Abort(ctx, upload.ID)
		return "", fmt.Errorf("set avatar: %w", err)
	}
	return *avatarURL, nil
}

func (s *Service) DeleteAvatar(ctx context.Context, userID uint) error {
	if userID == 0 {
		return fmt.Errorf("invalid user ID: %w", domain.ErrValidation)
	}
	return s.users.DeleteAvatar(ctx, userID)
}
