package auth

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"
)

func (s *Service) Register(ctx context.Context, input RegisterInput) error {
	normalizeRegisterInput(&input)

	err := validateInput(input)
	if err != nil {
		return fmt.Errorf("validation: %w", err)
	}

	conflicts, err := s.users.CheckUniquePhoneEmail(
		ctx,
		input.Email,
		nil,
	)
	if err != nil {
		return fmt.Errorf("check user uniqueness: %w", err)
	}
	fields := map[string]string{}
	if conflicts["email"] {
		fields["email"] = "email is already registered"
	}
	if len(fields) > 0 {
		return &domain.FieldError{
			Err:    domain.ErrUserAlreadyExists,
			Fields: fields,
		}
	}

	passHash, err := s.passwords.Hash(input.Password)
	if err != nil {
		return fmt.Errorf("password hash: %w", err)
	}

	user := domain.User{
		Name:         input.Name,
		LastName:     input.LastName,
		Email:        input.Email,
		PasswordHash: passHash,
		Role:         domain.DefaultUserRole,
	}

	err = s.users.Create(ctx, &user)
	if errors.Is(err, domain.ErrUserAlreadyExists) {
		return &domain.FieldError{Err: domain.ErrUserAlreadyExists, Fields: map[string]string{"email": "email is already registered"}}
	}
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	return nil
}
