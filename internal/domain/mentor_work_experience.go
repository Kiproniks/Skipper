package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const MaxMentorWorkExperience = 20

func NormalizeMentorWorkExperience(experience []MentorApplicationExperience) {
	for i := range experience {
		item := &experience[i]
		item.CompanyName = strings.TrimSpace(item.CompanyName)
		item.Position = strings.TrimSpace(item.Position)
		item.StartDate = strings.TrimSpace(item.StartDate)
		if item.EndDate != nil {
			endDate := strings.TrimSpace(*item.EndDate)
			item.EndDate = &endDate
		}
		if item.Description != nil {
			description := strings.TrimSpace(*item.Description)
			item.Description = &description
		}
	}
}

func ValidateMentorWorkExperience(experience []MentorApplicationExperience, field string, fields map[string]string) {
	for i, item := range experience {
		validateExperience(item, fmt.Sprintf("%s[%d].", field, i), fields)
	}
}

func validateExperience(item MentorApplicationExperience, prefix string, fields map[string]string) {
	for name, value := range map[string]string{"company_name": item.CompanyName, "position": item.Position} {
		if value == "" || utf8.RuneCountInString(value) > 200 || strings.ContainsRune(value, 0) {
			fields[prefix+name] = "must contain 1 to 200 valid characters"
		}
	}
	if item.Description != nil {
		description := *item.Description
		if utf8.RuneCountInString(description) > 3000 || strings.ContainsRune(description, 0) {
			fields[prefix+"description"] = "must contain at most 3000 valid characters"
		}
	}

	start, startValid := ParseWorkExperienceMonth(item.StartDate)
	if !startValid {
		fields[prefix+"start_date"] = "must be a valid month in YYYY-MM format"
	}
	if item.EndDate != nil {
		end, endValid := ParseWorkExperienceMonth(*item.EndDate)
		if !endValid {
			fields[prefix+"end_date"] = "must be a valid month in YYYY-MM format"
		} else if startValid && end.Before(start) {
			fields[prefix+"end_date"] = "must not be before start_date"
		}
	}
}

func ParseWorkExperienceMonth(value string) (time.Time, bool) {
	month, err := time.Parse("2006-01", value)
	return month, err == nil && month.Year() > 0
}
