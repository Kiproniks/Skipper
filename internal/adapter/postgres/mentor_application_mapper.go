package postgres

import "skipper-backend/internal/domain"

func mentorApplicationToDomain(row mentorApplicationRow) domain.MentorApplication {
	attachments := make([]domain.FileAttachment, len(row.Attachments))
	for i, file := range row.Attachments {
		attachments[i] = domain.FileAttachment{
			ID:          file.ID,
			Filename:    file.Filename,
			ContentType: file.ContentType,
			SizeBytes:   file.SizeBytes,
		}
	}
	return domain.MentorApplication{
		ID:               row.ID,
		UserID:           row.UserID,
		DateOfBirth:      row.DateOfBirth,
		Industry:         domain.DictionaryItem{ID: row.IndustryID, Name: row.IndustryName},
		Skills:           mentorApplicationSkillsToDomain(row.Skills),
		WorkExperience:   row.WorkExperience,
		Status:           row.Status,
		ApplicantComment: row.ApplicantComment,
		Comment:          row.Comment,
		ReviewerID:       row.ReviewerID,
		CreatedAt:        row.CreatedAt,
		ReviewedAt:       row.ReviewedAt,
		Attachments:      attachments,
	}
}

func mentorApplicationCardToDomain(row mentorApplicationCardRow) domain.MentorApplicationCard {
	return domain.MentorApplicationCard{
		ID:             row.ID,
		AuthorID:       row.AuthorID,
		AuthorName:     row.AuthorName,
		AuthorLastName: row.AuthorLastName,
		AvatarKey:      row.AvatarKey,
		Industry:       domain.DictionaryItem{ID: row.IndustryID, Name: row.IndustryName},
		Skills:         mentorApplicationSkillsToDomain(row.Skills),
		Status:         row.Status,
		ReviewerID:     row.ReviewerID,
		CreatedAt:      row.CreatedAt,
		ReviewedAt:     row.ReviewedAt,
	}
}

func mentorApplicationSkillsToDomain(rows []mentorApplicationSkillRow) []domain.MentorApplicationSkill {
	skills := make([]domain.MentorApplicationSkill, len(rows))
	for i, row := range rows {
		skills[i] = domain.MentorApplicationSkill{
			Skill: domain.Skill{
				ID:       row.ID,
				Name:     row.Name,
				Synonyms: row.Synonyms,
			},
			Action: row.Action,
		}
	}
	return skills
}
