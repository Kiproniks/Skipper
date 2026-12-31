package mentorapplication

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"skipper-backend/internal/domain"

	"github.com/go-playground/validator/v10"
)

func validateCreateInput(input *CreateInput) error {
	return validateApplicationInput(input, input.SkillIDs, input.WorkExperience, &input.ApplicantComment)
}

func validatePatchInput(input *PatchInput) error {
	if input.IndustryID == nil && input.SkillIDs == nil && input.WorkExperience == nil &&
		input.ApplicantComment == nil && input.DateOfBirth == nil && len(input.Files) == 0 && input.RemoveAttachmentIDs == nil {
		return fmt.Errorf("no application changes: %w", domain.ErrValidation)
	}

	return validateApplicationInput(input, input.SkillIDs, input.WorkExperience, input.ApplicantComment)
}

func parseApplicationDateOfBirth(value string) (time.Time, error) {
	date, err := time.Parse(time.DateOnly, value)
	if err != nil || date.Year() < 1 || date.Format(time.DateOnly) != value || date.After(time.Now().UTC()) {
		return time.Time{}, &domain.FieldError{
			Err:    domain.ErrValidation,
			Fields: map[string]string{"date_of_birth": "must be a valid date in YYYY-MM-DD format and not in the future"},
		}
	}

	return date, nil
}

func validateRejectInput(input RejectInput) error {
	fields := make(map[string]string)
	v := validator.New(validator.WithRequiredStructEnabled())
	err := v.Struct(input)
	if err != nil {
		var validationErrors validator.ValidationErrors
		if !errors.As(err, &validationErrors) {
			return err
		}
		for _, fieldError := range validationErrors {
			fields["comment"] = commentValidationMessage(fieldError)
		}
	}
	validateApplicationComment(input.Comment, "comment", fields)
	if len(fields) > 0 {
		return &domain.FieldError{Err: domain.ErrValidation, Fields: fields}
	}

	return nil
}

func validateApplicationInput(input any, skillIDs []int64, experience []domain.MentorApplicationExperience, applicantComment *string) error {
	fields := make(map[string]string)
	v := validator.New(validator.WithRequiredStructEnabled())
	err := v.Struct(input)
	if err != nil {
		var validationErrors validator.ValidationErrors
		if !errors.As(err, &validationErrors) {
			return err
		}
		for _, fieldError := range validationErrors {
			switch fieldError.Field() {
			case "IndustryID":
				fields["industry_id"] = "must be a positive BIGINT ID"
			case "SkillIDs":
				fields["skill_ids"] = fmt.Sprintf("must contain at most %d IDs", domain.MaxMentorSkills)
			case "WorkExperience":
				fields["work_experience"] = fmt.Sprintf("must contain at most %s items", fieldError.Param())
			case "ApplicantComment":
				fields["applicant_comment"] = commentValidationMessage(fieldError)
			case "DateOfBirth":
				fields["date_of_birth"] = "field is required"
			case "Files":
				fields["files"] = "must contain at most 5 files"
			default:
				if strings.HasPrefix(fieldError.StructField(), "RemoveAttachmentIDs") {
					fields["remove_attachment_ids"] = "must contain 1 to 5 unique positive BIGINT IDs"
				}
			}
		}
	}

	validateApplicationComment(applicantComment, "applicant_comment", fields)

	if fields["skill_ids"] == "" {
		seen := make(map[int64]struct{}, len(skillIDs))
		for i, id := range skillIDs {
			if id <= 0 {
				fields[fmt.Sprintf("skill_ids[%d]", i)] = "must be a positive BIGINT ID"
			} else if _, exists := seen[id]; exists {
				fields[fmt.Sprintf("skill_ids[%d]", i)] = "duplicate skill ID"
			}

			seen[id] = struct{}{}
		}
	}

	if fields["work_experience"] == "" {
		domain.ValidateMentorWorkExperience(experience, "work_experience", fields)
	}

	if len(fields) != 0 {
		return &domain.FieldError{Err: domain.ErrValidation, Fields: fields}
	}

	return nil
}

func validateApplicationComment(value *string, field string, fields map[string]string) {
	if value == nil {
		return
	}
	if strings.ContainsRune(*value, 0) {
		fields[field] = "must contain at most 3000 valid characters"
	} else if fields[field] == "" && strings.TrimSpace(*value) == "" {
		fields[field] = "must not be blank"
	}
}

func commentValidationMessage(fieldError validator.FieldError) string {
	switch fieldError.Tag() {
	case "required":
		return "field is required"
	case "min":
		return "must not be empty"
	default:
		return "must contain at most 3000 valid characters"
	}
}
