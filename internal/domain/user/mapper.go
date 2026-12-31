package user

import (
	"fmt"
	"skipper-backend/internal/domain"
	"skipper-backend/pkg/links"
)

func (s *Service) userToOutput(user *domain.User) (*UserOutput, error) {
	var objectLink *string
	var err error
	if user.AvatarKey != nil {
		objectLink, err = links.GetObjectLink(s.s3DomainName, *user.AvatarKey)
		if err != nil {
			return nil, fmt.Errorf("generate object link: %w", err)
		}
	} else {
		objectLink = nil
	}

	var dateOfBirth *string
	if user.DateOfBirth != nil {
		date := user.DateOfBirth.Format("2006-01-02")
		dateOfBirth = &date
	} else {
		dateOfBirth = nil
	}

	return &UserOutput{
		ID:          user.ID,
		Name:        user.Name,
		LastName:    user.LastName,
		Email:       user.Email,
		Role:        user.Role,
		PhoneNumber: user.PhoneNumber,
		DateOfBirth: dateOfBirth,
		AvatarURL:   objectLink,
	}, nil
}
