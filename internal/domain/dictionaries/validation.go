package dictionaries

import (
	"errors"
	"reflect"
	"strings"

	"skipper-backend/internal/domain"
	"skipper-backend/pkg/ids"

	"github.com/go-playground/validator/v10"
)

func parseSkillID(value string) (int64, error) {
	id, err := ids.ParseInt64(value)
	if err != nil {
		return 0, &domain.FieldError{Err: domain.ErrValidation, Fields: map[string]string{"id": "must be a positive BIGINT ID"}}
	}
	if id <= 0 {
		return 0, &domain.FieldError{Err: domain.ErrValidation, Fields: map[string]string{"id": "must be a positive BIGINT ID"}}
	}

	return id, nil
}

func validateDictionaryInput(input any) error {
	fieldNames := map[string]string{
		"Name":     "name",
		"Synonyms": "synonyms"}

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
			return err
		}
		for _, fieldError := range validationErrors {
			_, name, _ := strings.Cut(fieldError.Namespace(), ".")
			switch fieldError.Tag() {
			case "required":
				fields[name] = "field is required"
			case "min":
				fields[name] = "must not be empty"
			default:
				fields[name] = "invalid value"
			}
		}
	}

	patch, ok := input.(*PatchSkillInput)
	if ok && patch.Name == nil && patch.Synonyms == nil {
		fields["request"] = "at least one field must be provided"
	}
	if len(fields) > 0 {
		return &domain.FieldError{Err: domain.ErrValidation, Fields: fields}
	}

	return nil
}
