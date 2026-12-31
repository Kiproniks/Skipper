package mentorapplication

import "skipper-backend/internal/domain/files"

type Service struct {
	applications Repository
	avatarsURL   string
	files        *files.Service
}

func NewService(applications Repository, avatarsURL string, fileService *files.Service) *Service {
	return &Service{applications: applications, avatarsURL: avatarsURL, files: fileService}
}
