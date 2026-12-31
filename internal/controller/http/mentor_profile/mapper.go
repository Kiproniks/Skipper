package profile

import (
	"skipper-backend/internal/domain"
	domainprofile "skipper-backend/internal/domain/mentor_profile"
)

func profileToResponse(profile *domainprofile.ProfileOutput) ProfileResponse {
	response := ProfileResponse{
		ID:         profile.ID,
		Name:       profile.Name,
		LastName:   profile.LastName,
		AvatarURL:  profile.AvatarURL,
		IsOnline:   profile.IsOnline,
		LastSeenAt: profile.LastSeenAt,
	}
	if profile.MentorProfile == nil {
		return response
	}

	mentor := profile.MentorProfile
	result := &MentorProfileResponse{
		Headline:            mentor.Headline,
		About:               mentor.About,
		Contacts:            contactsToResponse(mentor.Contacts),
		AcceptingNewClients: mentor.AcceptingNewClients,
		Skills:              make([]SkillResponse, len(mentor.Skills)),
		HelpTopics:          mentor.HelpTopics,
		Industries:          make([]DictionaryItemResponse, len(mentor.Industries)),
		WorkExperience:      make([]WorkExperienceResponse, len(mentor.WorkExperience)),
		Services:            make([]MentorServiceResponse, len(mentor.Services)),
		Reviews:             make([]ReviewResponse, len(mentor.Reviews)),
	}

	for i, skill := range mentor.Skills {
		result.Skills[i] = SkillResponse{
			ID:       skill.ID,
			Name:     skill.Name,
			Synonyms: skill.Synonyms,
		}
	}

	for i, industry := range mentor.Industries {
		result.Industries[i] = DictionaryItemResponse{ID: industry.ID, Name: industry.Name}
	}

	for i, item := range mentor.WorkExperience {
		result.WorkExperience[i] = WorkExperienceResponse{
			CompanyName: item.CompanyName,
			Position:    item.Position,
			StartDate:   item.StartDate,
			EndDate:     item.EndDate,
			Description: item.Description,
		}
	}

	for i, service := range mentor.Services {
		result.Services[i] = MentorServiceResponse{
			ID:                     service.ID,
			Title:                  service.Title,
			Description:            service.Description,
			SessionsCount:          service.SessionsCount,
			SessionDurationMinutes: service.SessionDurationMinutes,
			PriceAmount:            service.PriceAmount,
			Currency:               service.Currency,
			IsActive:               service.IsActive,
		}
	}

	for i, item := range mentor.Reviews {
		result.Reviews[i] = ReviewResponse{
			ID:       item.ID,
			MentorID: item.MentorID,
			Author: ReviewAuthorResponse{
				ID:        item.Author.ID,
				Name:      item.Author.Name,
				LastName:  item.Author.LastName,
				AvatarURL: item.Author.AvatarURL,
			},
			Rating:    item.Rating,
			Text:      item.Text,
			CreatedAt: item.CreatedAt,
		}
	}
	if mentor.Stats != nil {
		result.Stats = &MentorStatsResponse{
			CompletedSessionsCount: mentor.Stats.CompletedSessionsCount,
			ReviewsCount:           mentor.Stats.ReviewsCount,
			RatingAverage:          mentor.Stats.RatingAverage,
		}
	}

	response.MentorProfile = result

	return response
}

func patchProfileToInput(userID uint, request PatchProfileRequest) domainprofile.PatchProfileInput {
	input := domainprofile.PatchProfileInput{UserID: userID}
	if request.MentorProfile == nil {
		return input
	}

	mentor := request.MentorProfile
	input.MentorProfile = &domainprofile.PatchMentorProfileInput{
		Headline:               mentor.Headline,
		About:                  mentor.About,
		Contacts:               mentor.Contacts,
		AcceptingNewClients:    mentor.AcceptingNewClients,
		HelpTopics:             mentor.HelpTopics,
		SkillIDsProvided:       mentor.SkillIDs != nil,
		IndustryIDsProvided:    mentor.IndustryIDs != nil,
		WorkExperienceProvided: mentor.WorkExperience != nil,
	}

	return input
}

func contactsToResponse(contacts []domain.ProfileContact) []map[string]string {
	response := make([]map[string]string, len(contacts))
	for i, contact := range contacts {
		response[i] = map[string]string{contact.Service: contact.URL}
	}

	return response
}
