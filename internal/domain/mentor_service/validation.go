package mentorservice

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"skipper-backend/internal/domain"
	"skipper-backend/pkg/ids"
	"skipper-backend/pkg/markdown"

	"github.com/go-playground/validator/v10"
)

func parseServiceID(value string) (int32, error) {
	id, err := ids.ParseInt32(value)
	if err != nil || id <= 0 {
		return 0, &domain.FieldError{
			Err:    domain.ErrValidation,
			Fields: map[string]string{"id": "must be a positive INTEGER ID"},
		}
	}

	return id, nil
}

func validateCreateServiceInput(input *CreateServiceInput) error {
	if input == nil {
		return &domain.FieldError{
			Err:    domain.ErrValidation,
			Fields: map[string]string{"request": "request is required"},
		}
	}

	fields, err := serviceValidationFields(input)
	if err != nil {
		return err
	}

	validateServiceTexts(fields, &input.Title, &input.Description)
	if len(fields) > 0 {
		return &domain.FieldError{Err: domain.ErrValidation, Fields: fields}
	}

	return nil
}

func validatePatchServiceInput(input *PatchServiceInput) error {
	if input == nil {
		return &domain.FieldError{Err: domain.ErrValidation, Fields: map[string]string{"request": "request is required"}}
	}

	fields, err := serviceValidationFields(input)
	if err != nil {
		return err
	}

	if input.Title == nil &&
		input.Description == nil &&
		input.SessionsCount == nil &&
		input.SessionDurationMinutes == nil &&
		input.PriceAmount == nil &&
		input.Currency == nil &&
		input.IsActive == nil {
		fields["request"] = "at least one field must be provided"
	}

	validateServiceTexts(fields, input.Title, input.Description)
	if len(fields) > 0 {
		return &domain.FieldError{Err: domain.ErrValidation, Fields: fields}
	}

	return nil
}

func serviceValidationFields(input any) (map[string]string, error) {
	fieldNames := map[string]string{
		"UserID": "user_id", "Title": "title", "Description": "description",
		"SessionsCount": "sessions_count", "SessionDurationMinutes": "session_duration_minutes",
		"PriceAmount": "price_amount", "Currency": "currency", "IsActive": "is_active",
	}

	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		if name, ok := fieldNames[field.Name]; ok {
			return name
		}
		return field.Name
	})

	fields := make(map[string]string)
	err := v.Struct(input)
	if err != nil {
		var validationErrors validator.ValidationErrors
		if !errors.As(err, &validationErrors) {
			return nil, err
		}
		for _, fieldError := range validationErrors {
			fields[fieldError.Field()] = serviceValidationMessage(fieldError)
		}
	}

	return fields, nil
}

func validateServiceTexts(fields map[string]string, title, description *string) {
	if title != nil && strings.TrimSpace(*title) == "" {
		fields["title"] = "must not be empty"
	}

	if description != nil {
		if strings.TrimSpace(*description) == "" {
			fields["description"] = "must not be empty"
		} else if fields["description"] == "" {
			err := markdown.Validate(*description)
			if err != nil {
				fields["description"] = err.Error()
			}
		}
	}
}

func serviceValidationMessage(fieldError validator.FieldError) string {
	switch fieldError.Tag() {
	case "required":
		return "field is required"
	case "min":
		return fmt.Sprintf("must contain at least %s characters", fieldError.Param())
	case "max":
		return fmt.Sprintf("must contain at most %s characters", fieldError.Param())
	case "gte":
		return "must be greater than or equal to zero"
	case "lte":
		return "exceeds the supported range"
	case "oneof":
		return "must be RUB"
	default:
		return "invalid value"
	}
}
