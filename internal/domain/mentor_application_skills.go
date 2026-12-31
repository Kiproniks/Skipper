package domain

import "fmt"

func CheckMentorApplicationSkills(industryExists bool, skillIDs, existingSkillIDs, industrySkillIDs []int64) error {
	if !industryExists {
		return &FieldError{Err: ErrValidation, Fields: map[string]string{"industry_id": "unknown industry ID"}}
	}

	existing := make(map[int64]bool, len(existingSkillIDs))
	for _, id := range existingSkillIDs {
		existing[id] = true
	}
	linked := make(map[int64]bool, len(industrySkillIDs))
	for _, id := range industrySkillIDs {
		linked[id] = true
	}

	fields := make(map[string]string)
	for i, id := range skillIDs {
		field := fmt.Sprintf("skill_ids[%d]", i)
		if !existing[id] {
			fields[field] = "unknown skill ID"
		} else if !linked[id] {
			fields[field] = "skill does not belong to the selected industry"
		}
	}
	if len(fields) > 0 {
		return &FieldError{Err: ErrValidation, Fields: fields}
	}

	return nil
}
