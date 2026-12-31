package domain

import "time"

func CheckMentorApplicationContent(repeat bool, skillCount, experienceCount, attachmentCount int) error {
	if skillCount > 0 {
		return nil
	}
	if !repeat {
		return &FieldError{
			Err: ErrValidation,
			Fields: map[string]string{
				"skill_ids": "a first application must contain at least one skill",
			},
		}
	}
	if experienceCount > 0 || attachmentCount > 0 {
		return nil
	}
	return &FieldError{
		Err: ErrValidation,
		Fields: map[string]string{
			"skill_ids": "an application must contain a skill, work experience or an attachment",
		},
	}
}

func CheckMentorApplicationBirthDate(account, application *time.Time) error {
	if account == nil || application == nil || account.Format(time.DateOnly) == application.Format(time.DateOnly) {
		return nil
	}
	return &FieldError{
		Err: ErrValidation,
		Fields: map[string]string{
			"date_of_birth": "must match the date of birth in the account",
		},
	}
}

func CheckMentorApplicationPatch(userID, authorID uint, status MentorApplicationStatus, fieldsChanged, filesAdded bool, removed int) error {
	err := CheckOwner(userID, authorID)
	if err != nil {
		return err
	}
	if status == MentorApplicationNew {
		return nil
	}
	if status == MentorApplicationPending && filesAdded && !fieldsChanged && removed == 0 {
		return nil
	}
	return ErrInvalidState
}
