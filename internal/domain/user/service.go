package user

import (
	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/files"
)

type Service struct {
	users        UserRepository
	passwords    PasswordService
	connections  domain.SessionConnections
	files        *files.Service
	s3DomainName string
}

func NewService(
	userRepo UserRepository,
	passwords PasswordService,
	connections domain.SessionConnections,
	fileService *files.Service,
	avatarsBucketGlobal string,
) *Service {
	return &Service{
		users:        userRepo,
		passwords:    passwords,
		connections:  connections,
		files:        fileService,
		s3DomainName: avatarsBucketGlobal,
	}
}
