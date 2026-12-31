package dispute

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"skipper-backend/internal/domain"

	"github.com/go-playground/validator/v10"
)

var disputeValidator = validator.New(validator.WithRequiredStructEnabled())

func validateInput(input any) error {
	fields := make(map[string]string)
	err := disputeValidator.Struct(input)
	if err != nil {
		var validationErrors validator.ValidationErrors
		if !errors.As(err, &validationErrors) {
			return err
		}
		for _, field := range validationErrors {
			message := "invalid value"
			switch field.Tag() {
			case "required", "required_if":
				message = "field is required and must not be null"
			case "min":
				message = "must not be blank"
			case "max":
				message = fmt.Sprintf("must contain at most %s characters", field.Param())
			case "excluded_if":
				message = "must not be provided for claim"
			case "oneof":
				message = "must be one of: " + field.Param()
			}
			fields[strings.ToLower(field.Field())] = message
		}
	}
	var values []string
	switch value := input.(type) {
	case OpenInput:
		values = append(values, value.Reason)
		if value.Comment != nil {
			values = append(values, *value.Comment)
		}
	case UpdateInput:
		if value.Comment != nil {
			values = append(values, *value.Comment)
		}
	}
	for _, value := range values {
		if !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
			fields["request"] = "must contain valid text without null characters"
		}
	}
	if len(fields) > 0 {
		return &domain.FieldError{
			Err:    domain.ErrValidation,
			Fields: fields,
		}
	}
	return nil
}
