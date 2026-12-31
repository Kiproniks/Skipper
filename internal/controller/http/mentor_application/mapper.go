package mentorapplication

import (
	"time"

	"skipper-backend/internal/controller/http/dictionaries"
	"skipper-backend/internal/domain"
	domainapplication "skipper-backend/internal/domain/mentor_application"
)

func applicationToResponse(application *domain.MentorApplication) ApplicationResponse {
	attachments := make([]AttachmentResponse, len(application.Attachments))
	for i, file := range application.Attachments {
		attachments[i] = AttachmentResponse{ID: file.ID, Filename: file.Filename, ContentType: file.ContentType, SizeBytes: file.SizeBytes}
	}
	var dateOfBirth *string
	if application.DateOfBirth != nil {
		date := application.DateOfBirth.Format(time.DateOnly)
		dateOfBirth = &date
	}

	return ApplicationResponse{
		ID:               application.ID,
		UserID:           application.UserID,
		DateOfBirth:      dateOfBirth,
		Industry:         dictionaries.IndustryResponse{ID: application.Industry.ID, Name: application.Industry.Name},
		Skills:           applicationSkillsToResponse(application.Skills),
		WorkExperience:   application.WorkExperience,
		Attachments:      attachments,
		Status:           application.Status,
		Comment:          application.Comment,
		ApplicantComment: application.ApplicantComment,
		ReviewerID:       application.ReviewerID,
		CreatedAt:        application.CreatedAt,
		ReviewedAt:       application.ReviewedAt,
	}
}

func adminApplicationCardsToResponse(cards []domainapplication.AdminApplicationCardOutput) AdminApplicationCardsResponse {
	items := make([]AdminApplicationCardResponse, len(cards))
	for i, card := range cards {
		items[i] = AdminApplicationCardResponse{
			ID: card.ID,
			Author: ApplicationAuthorResponse{
				ID:        card.Author.ID,
				Name:      card.Author.Name,
				LastName:  card.Author.LastName,
				AvatarURL: card.Author.AvatarURL,
			},
			Industry:   dictionaries.IndustryResponse{ID: card.Industry.ID, Name: card.Industry.Name},
			Skills:     applicationSkillsToResponse(card.Skills),
			Status:     card.Status,
			ReviewerID: card.ReviewerID,
			CreatedAt:  card.CreatedAt,
			ReviewedAt: card.ReviewedAt,
		}
	}

	return AdminApplicationCardsResponse{Items: items}
}

func applicationSkillsToResponse(skills []domain.MentorApplicationSkill) []ApplicationSkillResponse {
	items := make([]ApplicationSkillResponse, len(skills))
	for i, skill := range skills {
		items[i] = ApplicationSkillResponse{
			ID:       skill.ID,
			Name:     skill.Name,
			Synonyms: skill.Synonyms,
			Action:   skill.Action,
		}
	}
	return items
}
