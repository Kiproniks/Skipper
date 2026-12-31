package profile

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"skipper-backend/internal/domain"

	"github.com/go-playground/validator/v10"
)

func validatePatchProfileInput(input *PatchProfileInput) error {
	if input == nil {
		return &domain.FieldError{
			Err:    domain.ErrValidation,
			Fields: map[string]string{"request": "request is required"},
		}
	}

	fieldNames := map[string]string{
		"UserID":              "user_id",
		"MentorProfile":       "mentor_profile",
		"Headline":            "headline",
		"About":               "about",
		"AcceptingNewClients": "accepting_new_clients",
		"SkillIDsProvided":    "skill_ids",
		"HelpTopics":          "help_topics",
		"IndustryIDsProvided": "industry_ids",
		"WorkExperience":      "work_experience",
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
			return err
		}
		for _, fieldError := range validationErrors {
			_, name, _ := strings.Cut(fieldError.Namespace(), ".")
			fields[name] = profileValidationMessage(fieldError)
		}
	}

	mentor := input.MentorProfile
	if mentor != nil {
		if mentor.Headline == nil &&
			mentor.About == nil &&
			mentor.Contacts == nil &&
			mentor.AcceptingNewClients == nil &&
			!mentor.SkillIDsProvided &&
			mentor.HelpTopics == nil &&
			!mentor.IndustryIDsProvided &&
			mentor.WorkExperience == nil &&
			!mentor.WorkExperienceProvided {
			fields["mentor_profile"] = "at least one field must be provided"
		}
		if mentor.WorkExperienceProvided && mentor.WorkExperience == nil {
			fields["mentor_profile.work_experience"] = "must be an array"
		} else if fields["mentor_profile.work_experience"] == "" {
			domain.ValidateMentorWorkExperience(mentor.WorkExperience, "mentor_profile.work_experience", fields)
		}

		for name, value := range map[string]*string{
			"headline": mentor.Headline,
			"about":    mentor.About,
		} {
			if value != nil && strings.TrimSpace(*value) == "" {
				fields["mentor_profile."+name] = "must not be empty"
			}
		}

		for i, topic := range mentor.HelpTopics {
			field := fmt.Sprintf("mentor_profile.help_topics[%d]", i)
			if strings.TrimSpace(topic) == "" {
				fields[field] = "must contain a non-whitespace character"
			} else if strings.ContainsRune(topic, 0) {
				fields[field] = "must not contain a null character"
			}
		}
	}

	if len(fields) == 0 {
		return nil
	}

	return &domain.FieldError{Err: domain.ErrValidation, Fields: fields}
}

func profileValidationMessage(fieldError validator.FieldError) string {
	switch fieldError.Tag() {
	case "required":
		return "field is required"

	case "min", "max":
		unit := "characters"
		if fieldError.Kind() == reflect.Slice {
			unit = "items"
		}
		bound := "at least"
		if fieldError.Tag() == "max" {
			bound = "at most"
		}
		return fmt.Sprintf("must contain %s %s %s", bound, fieldError.Param(), unit)

	case "unique":
		return "must not contain duplicate topics"

	case "eq":
		return "cannot be changed through the profile"

	default:
		return "invalid value"
	}
}
