package chat

import (
	"context"

	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/files"
)

func (s *Service) DownloadAttachment(ctx context.Context, userID uint, rawChatID, rawFileID string) (*files.DownloadOutput, error) {
	if userID == 0 {
		return nil, domain.ErrUnauthorized
	}

	chatID, err := domain.ParseBigIntID(rawChatID)
	if err != nil {
		return nil, err
	}
	fileID, err := domain.ParseBigIntID(rawFileID)
	if err != nil {
		return nil, err
	}
	file, err := s.chats.DownloadAttachment(ctx, chatID, userID, fileID)
	if err != nil {
		return nil, err
	}
	return s.files.PresignDownload(ctx, *file)
}
