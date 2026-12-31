package auth

import (
	"errors"
	"fmt"
	"time"

	"skipper-backend/internal/domain"

	"github.com/go-playground/validator/v10"
)

func validateWebSocketTicketInput(input CreateWebSocketTicketInput, now time.Time) error {
	err := validateInput(input)
	if err != nil {
		return domain.ErrUnauthorized
	}
	if !input.AccessExpiresAt.After(now) {
		return domain.ErrUnauthorized
	}
	return nil
}

func validateWebSocketAuthInput(input any) error {
	err := validateInput(input)
	if err != nil {
		return domain.ErrUnauthorized
	}
	return nil
}

func validateInput(input any) error {
	v := validator.New(validator.WithRequiredStructEnabled())

	err := v.Struct(input)
	if err == nil {
		return nil
	}

	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return err
	}

	fieldNames := map[string]string{
		"Name":            "name",
		"LastName":        "last_name",
		"Email":           "email",
		"Password":        "password",
		"UserID":          "user_id",
		"CurrentPassword": "current_password",
		"NewPassword":     "new_password",
	}

	fields := make(map[string]string)

	for _, fieldError := range validationErrors {
		fieldName, ok := fieldNames[fieldError.Field()]
		if !ok {
			fieldName = fieldError.Field()
		}

		var message string

		switch fieldError.Tag() {
		case "required":
			message = "field is required"

		case "email":
			message = "invalid email format"

		case "min":
			message = fmt.Sprintf(
				"must contain at least %s characters",
				fieldError.Param(),
			)

		case "max":
			message = fmt.Sprintf(
				"must contain at most %s characters",
				fieldError.Param(),
			)

		default:
			message = "invalid value"
		}

		fields[fieldName] = message
	}

	return &domain.FieldError{
		Err:    domain.ErrValidation,
		Fields: fields,
	}
}
