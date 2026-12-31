package helprequest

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

var helpRequestValidator = validator.New(validator.WithRequiredStructEnabled())

func validateCreateInput(input CreateInput) error {
	return validateWriteInput(input, &input.Title, &input.Description, false)
}

func validatePatchInput(input PatchInput) error {
	empty := input.Title == nil && input.Description == nil && !input.BudgetProvided && !input.IndustryProvided && !input.DeadlineProvided && input.Status == nil
	return validateWriteInput(input, input.Title, input.Description, empty)
}

func validateWriteInput(input any, title, description *string, empty bool) error {
	fields := make(map[string]string)
	err := helpRequestValidator.Struct(input)
	if err != nil {
		var validationErrors validator.ValidationErrors
		if !errors.As(err, &validationErrors) {
			return err
		}
		names := map[string]string{
			"UserID":         "user_id",
			"Title":          "title",
			"Description":    "description",
			"Budget":         "budget",
			"BudgetProvided": "budget",
			"IndustryID":     "industry_id",
			"Status":         "status",
		}
		for _, field := range validationErrors {
			fields[names[field.Field()]] = helpRequestValidationMessage(field)
		}
	}
	if empty {
		fields["request"] = "at least one field must be provided"
	}
	for name, value := range map[string]*string{
		"title":       title,
		"description": description,
	} {
		if value != nil && (!utf8.ValidString(*value) || strings.ContainsRune(*value, 0)) {
			fields[name] = "must contain valid text without null characters"
		}
	}
	if description != nil && fields["description"] == "" {
		err = markdown.Validate(*description)
		if err != nil {
			fields["description"] = err.Error()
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

func helpRequestValidationMessage(field validator.FieldError) string {
	switch field.Tag() {
	case "required":
		return "field is required"
	case "min":
		return "must not be blank"
	case "max":
		return fmt.Sprintf("must contain at most %s characters", field.Param())
	case "gte":
		return "must be greater than or equal to zero"
	case "gt":
		return "must be positive"
	case "oneof":
		return "must be closed"
	default:
		return "invalid value"
	}
}

func parseHelpRequestDeadline(value *string) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}
	date, err := time.Parse(time.DateOnly, *value)
	if err != nil || date.Year() < 1 || date.Format(time.DateOnly) != *value {
		return nil, &domain.FieldError{
			Err: domain.ErrValidation,
			Fields: map[string]string{
				"deadline": "must be a valid date in YYYY-MM-DD format",
			},
		}
	}
	return &date, nil
}
