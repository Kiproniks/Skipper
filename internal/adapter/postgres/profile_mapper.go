package postgres

import "skipper-backend/internal/domain"

func profileToDomain(row profileRow) domain.MentorProfile {
	contacts := make([]domain.ProfileContact, len(row.Contacts))
	for i, contact := range row.Contacts {
		contacts[i] = domain.ProfileContact{Service: contact["service"], URL: contact["url"]}
	}
	mentor := domain.MentorProfile{
		Stats: domain.MentorStats{
			CompletedSessionsCount: row.CompletedSessionsCount,
			ReviewsCount:           row.ReviewsCount,
			RatingAverage:          row.RatingAverage,
		},
		Reviews:    make([]domain.Review, len(row.Reviews)),
		UserID:     row.UserID,
		Contacts:   contacts,
		HelpTopics: row.HelpTopics,
		CreatedAt:  row.CreatedAt,
		UpdatedAt:  row.UpdatedAt,
	}
	for i, item := range row.Reviews {
		mentor.Reviews[i] = reviewToDomain(item)
	}
	if row.Headline != nil {
		mentor.Headline = *row.Headline
	}
	if row.About != nil {
		mentor.About = *row.About
	}
	if row.AcceptingNewClients != nil {
		mentor.AcceptingNewClients = *row.AcceptingNewClients
	}

	if row.Skills != nil {
		mentor.Skills = make([]domain.Skill, len(row.Skills))
		for i, skill := range row.Skills {
			mentor.Skills[i] = skillToDomain(skill)
		}
	}
	if row.Industries != nil {
		mentor.Industries = make([]domain.DictionaryItem, len(row.Industries))
		for i, industry := range row.Industries {
			mentor.Industries[i] = domain.DictionaryItem{
				ID:   industry.ID,
				Name: industry.Name,
			}
		}
	}
	if row.WorkExperience != nil {
		mentor.WorkExperience = make([]domain.WorkExperience, len(row.WorkExperience))
		for i, experience := range row.WorkExperience {
			mentor.WorkExperience[i] = domain.WorkExperience{
				ID:          experience.ID,
				UserID:      experience.UserID,
				CompanyName: experience.CompanyName,
				Position:    experience.Position,
				StartDate:   experience.StartDate,
				EndDate:     experience.EndDate,
				Description: experience.Description,
				SortOrder:   experience.SortOrder,
			}
		}
	}

	return mentor
}

func profileToRow(mentor domain.MentorProfile) profileRow {
	row := profileRow{
		UserID:              mentor.UserID,
		Headline:            &mentor.Headline,
		About:               &mentor.About,
		Contacts:            profileContactsToRow(mentor.Contacts),
		HelpTopics:          mentor.HelpTopics,
		AcceptingNewClients: &mentor.AcceptingNewClients,
		CreatedAt:           mentor.CreatedAt,
		UpdatedAt:           mentor.UpdatedAt,
	}

	if mentor.Skills != nil {
		row.Skills = make([]skillRow, len(mentor.Skills))
		for i, skill := range mentor.Skills {
			row.Skills[i] = skillToRow(skill)
		}
	}
	if mentor.Industries != nil {
		row.Industries = make([]dictionaryItemRow, len(mentor.Industries))
		for i, industry := range mentor.Industries {
			row.Industries[i] = dictionaryItemRow{
				ID:   industry.ID,
				Name: industry.Name,
			}
		}
	}
	if mentor.WorkExperience != nil {
		row.WorkExperience = make([]workExperienceRow, len(mentor.WorkExperience))
		for i, experience := range mentor.WorkExperience {
			row.WorkExperience[i] = workExperienceRow{
				ID:          experience.ID,
				UserID:      experience.UserID,
				CompanyName: experience.CompanyName,
				Position:    experience.Position,
				StartDate:   experience.StartDate,
				EndDate:     experience.EndDate,
				Description: experience.Description,
				SortOrder:   experience.SortOrder,
			}
		}
	}

	return row
}

func profileChangesToRow(changes domain.MentorProfileChanges) profileRow {
	row := profileRow{
		Headline:            changes.Headline,
		About:               changes.About,
		Contacts:            profileContactsToRow(changes.Contacts),
		HelpTopics:          changes.HelpTopics,
		AcceptingNewClients: changes.AcceptingNewClients,
	}

	return row
}

func profileContactsToRow(contacts []domain.ProfileContact) []map[string]string {
	if contacts == nil {
		return nil
	}

	rows := make([]map[string]string, len(contacts))
	for i, contact := range contacts {
		rows[i] = map[string]string{"service": contact.Service, "url": contact.URL}
	}

	return rows
}
