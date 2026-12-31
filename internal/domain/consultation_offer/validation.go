package consultationoffer

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"skipper-backend/internal/domain"
	"skipper-backend/pkg/markdown"

	"github.com/go-playground/validator/v10"
)

var offerValidator = validator.New(validator.WithRequiredStructEnabled())

func validateCreateInput(input CreateInput, startsAt *time.Time, now time.Time) error {
	fields := make(map[string]string)
	err := offerValidator.Struct(input)
	if err != nil {
		var validationErrors validator.ValidationErrors
		if !errors.As(err, &validationErrors) {
			return err
		}
		names := map[string]string{"UserID": "user_id", "ChatID": "chat_id", "Title": "title", "Description": "description", "StartsAt": "starts_at", "DurationMinutes": "duration_minutes", "Price": "price", "ConsultationType": "consultation_type", "SessionsCount": "sessions_count"}
		for _, field := range validationErrors {
			fields[names[field.Field()]] = offerValidationMessage(field)
		}
	}
	if startsAt != nil && !startsAt.After(now) {
		fields["starts_at"] = "must be in the future"
	}

	for name, value := range map[string]string{"title": input.Title, "description": input.Description} {
		if !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
			fields[name] = "must contain valid text without null characters"
		}
	}
	if input.Description != "" {
		err = markdown.Validate(input.Description)
		if err != nil {
			fields["description"] = err.Error()
		}
	}
	if len(fields) > 0 {
		return &domain.FieldError{Err: domain.ErrValidation, Fields: fields}
	}
	return nil
}

func offerValidationMessage(field validator.FieldError) string {
	switch field.Tag() {
	case "required":
		return "field is required"
	case "required_if":
		return "field is required for series consultations"
	case "excluded_unless":
		return "must only be provided for series consultations"
	case "excluded_if":
		return "must not be provided for goal consultations"
	case "gt":
		return fmt.Sprintf("must be greater than %s", field.Param())
	case "gte":
		return fmt.Sprintf("must be greater than or equal to %s", field.Param())
	case "lte":
		return fmt.Sprintf("must be less than or equal to %s", field.Param())
	case "max":
		return fmt.Sprintf("must contain at most %s characters", field.Param())
	case "oneof":
		return "must be one of: " + strings.Join(strings.Fields(field.Param()), ", ")
	default:
		return "invalid value"
	}
}
