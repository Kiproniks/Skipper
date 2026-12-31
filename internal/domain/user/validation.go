package user

import (
	"errors"
	"fmt"
	"skipper-backend/internal/domain"

	"github.com/go-playground/validator/v10"
)

func validatePatchUserInput(input *PatchUserInput) error {
	if input.Name == nil &&
		input.LastName == nil &&
		input.PhoneNumber == nil &&
		input.phoneNumberProvided == false {
		return domain.ErrValidation
	}

	v := validator.New(validator.WithRequiredStructEnabled())

	err := v.Struct(input)
	if err == nil {
		return nil
	}

	fieldNames := map[string]string{
		"Name":        "name",
		"LastName":    "last_name",
		"PhoneNumber": "phone_number",
	}

	fields := make(map[string]string)

	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return err
	}

	for _, fieldError := range validationErrors {
		fieldName, ok := fieldNames[fieldError.Field()]
		if !ok {
			fieldName = fieldError.Field()
		}

		var message string

		switch fieldError.Tag() {
		case "min":
			message = fmt.Sprintf("must contain at least %s characters", fieldError.Param())

		case "e164":
			message = "phone number must use E.164 format"
		case "startswith":
			message = "phone number must start with \"+\""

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

func validateDeleteUserInput(input *DeleteUserInput) error {
	v := validator.New(validator.WithRequiredStructEnabled())
	err := v.Struct(input)
	if err == nil {
		return nil
	}

	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return err
	}
	fields := make(map[string]string)
	for _, fieldError := range validationErrors {
		switch fieldError.Field() {
		case "UserID":
			fields["user_id"] = "field is required"
		case "CurrentPassword":
			fields["current_password"] = "field is required"
		}
	}
	return &domain.FieldError{Err: domain.ErrValidation, Fields: fields}
}

func validateAvatarInput(input *AvatarInput) error {
	if input == nil {
		return fmt.Errorf("invalid request: %w", domain.ErrValidation)
	}
	v := validator.New(validator.WithRequiredStructEnabled())
	err := v.Struct(input)
	if err == nil {
		return nil
	}
	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return err
	}
	fields := make(map[string]string)
	for _, fieldError := range validationErrors {
		switch fieldError.Field() {
		case "UserID":
			fields["user_id"] = "must be positive"
		case "Body":
			fields["file"] = "file is required"
		}
	}
	return &domain.FieldError{Err: domain.ErrValidation, Fields: fields}
}
