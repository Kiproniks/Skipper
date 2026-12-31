package article

import (
	"errors"

	"skipper-backend/internal/domain"

	"github.com/go-playground/validator/v10"
)

var articleValidator = validator.New(validator.WithRequiredStructEnabled())

func validateListFilter(filter domain.ArticleFilter) error {
	err := articleValidator.Struct(filter)
	if err != nil {
		var validationErrors validator.ValidationErrors
		if !errors.As(err, &validationErrors) {
			return err
		}
		fields := make(map[string]string)
		for _, field := range validationErrors {
			switch field.Field() {
			case "MentorID":
				fields["mentor_id"] = "must be a positive BIGINT ID"
			case "Limit":
				fields["limit"] = "must be an integer between 1 and 100"
			case "Offset":
				fields["offset"] = "must be a non-negative integer"
			}
		}
		return &domain.FieldError{Err: domain.ErrValidation, Fields: fields}
	}
	return nil
}
