package review

import (
	"errors"
	"strings"
	"unicode/utf8"

	"skipper-backend/internal/domain"

	"github.com/go-playground/validator/v10"
)

var reviewValidator = validator.New(validator.WithRequiredStructEnabled())

func validateCreateInput(input CreateInput) error {
	return validateInput(input, input.Text)
}

func validateUpdateInput(input UpdateInput) error {
	if input.Rating == nil && !input.TextProvided {
		return &domain.FieldError{
			Err:    domain.ErrValidation,
			Fields: map[string]string{"body": "must include rating or text"},
		}
	}
	return validateInput(input, input.Text)
}

func validateInput(input any, text *string) error {
	fields := make(map[string]string)
	err := reviewValidator.Struct(input)
	if err != nil {
		var validationErrors validator.ValidationErrors
		if !errors.As(err, &validationErrors) {
			return err
		}
		names := map[string]string{
			"UserID":         "user_id",
			"ConsultationID": "consultation_id",
			"Rating":         "rating",
			"Text":           "text",
		}
		for _, field := range validationErrors {
			fields[names[field.Field()]] = "invalid value"
		}
	}
	if text != nil && (!utf8.ValidString(*text) || strings.ContainsRune(*text, 0)) {
		fields["text"] = "must contain valid text without null characters"
	}
	if len(fields) > 0 {
		return &domain.FieldError{
			Err:    domain.ErrValidation,
			Fields: fields,
		}
	}
	return nil
}
