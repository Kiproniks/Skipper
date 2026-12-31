package notification

import (
	"errors"

	"skipper-backend/internal/domain"

	"github.com/go-playground/validator/v10"
)

var notificationValidator = validator.New(validator.WithRequiredStructEnabled())

func validateCommand(input any) error {
	err := notificationValidator.Struct(input)
	if err == nil {
		return nil
	}
	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return err
	}
	names := map[string]string{
		"ID":     "notification_id",
		"IsRead": "is_read",
	}
	fields := make(map[string]string, len(validationErrors))
	for _, field := range validationErrors {
		fields[names[field.Field()]] = "invalid value"
	}
	return &domain.FieldError{
		Err:    domain.ErrValidation,
		Fields: fields,
	}
}
