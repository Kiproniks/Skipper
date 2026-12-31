package consultation

import (
	"errors"
	"strings"
	"unicode/utf8"

	"skipper-backend/internal/domain"

	"github.com/go-playground/validator/v10"
)

var consultationValidator = validator.New(validator.WithRequiredStructEnabled())

func validateActionInput(rawID string, userID uint) (uint, error) {
	if userID == 0 {
		return 0, domain.ErrUnauthorized
	}
	return domain.ParseBigIntID(rawID)
}

func validateCancelInput(input CancelInput) error {
	fields := make(map[string]string)
	err := consultationValidator.Struct(input)
	if err != nil {
		var validationErrors validator.ValidationErrors
		if !errors.As(err, &validationErrors) {
			return err
		}
		for _, field := range validationErrors {
			if field.Field() == "Reason" {
				fields["reason"] = "must contain between 1 and 1000 characters"
			}
		}
	}
	if !utf8.ValidString(input.Reason) || strings.ContainsRune(input.Reason, 0) {
		fields["reason"] = "must contain valid text without null characters"
	}
	if len(fields) > 0 {
		return &domain.FieldError{Err: domain.ErrValidation, Fields: fields}
	}
	return nil
}

func validateProgressInput(input ProgressInput) error {
	err := consultationValidator.Struct(input)
	if err != nil {
		var validationErrors validator.ValidationErrors
		if !errors.As(err, &validationErrors) {
			return err
		}
		return &domain.FieldError{Err: domain.ErrValidation, Fields: map[string]string{"completed_sessions_count": "must be an integer between 0 and 100"}}
	}
	return nil
}
