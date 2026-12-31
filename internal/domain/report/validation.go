package report

import (
	"errors"
	"strings"

	"skipper-backend/internal/domain"

	"github.com/go-playground/validator/v10"
)

var reportValidator = validator.New(validator.WithRequiredStructEnabled())

func validateInput(input any) error {
	fields := make(map[string]string)
	err := reportValidator.Struct(input)
	if err != nil {
		var validationErrors validator.ValidationErrors
		if !errors.As(err, &validationErrors) {
			return err
		}
		names := map[string]string{
			"TargetType": "target_type",
			"TargetID":   "target_id",
			"Reason":     "reason",
			"Status":     "status",
			"Decision":   "decision",
			"Action":     "decision.action",
			"Comment":    "decision.comment",
			"Fields":     "decision.fields",
		}
		for _, field := range validationErrors {
			name, _, _ := strings.Cut(field.Field(), "[")
			fields[names[name]] = "invalid value"
		}
	}
	switch value := input.(type) {
	case CreateInput:
		if strings.ContainsRune(value.Reason, 0) {
			fields["reason"] = "must not contain null characters"
		}
	case UpdateInput:
		if value.Decision != nil && strings.ContainsRune(value.Decision.Comment, 0) {
			fields["decision.comment"] = "must not contain null characters"
		}
	}
	if len(fields) == 0 {
		return nil
	}
	return &domain.FieldError{
		Err:    domain.ErrValidation,
		Fields: fields,
	}
}
