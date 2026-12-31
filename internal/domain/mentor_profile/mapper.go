package profile

import (
	"fmt"

	"skipper-backend/internal/domain"
	"skipper-backend/pkg/links"
)

func (s *Service) profileToOutput(user *domain.User, mentor *domain.MentorProfile, services []domain.MentorService) (*ProfileOutput, error) {
	output := &ProfileOutput{
		ID:       user.ID,
		Name:     user.Name,
		LastName: user.LastName,
		IsOnline: s.presence.IsOnline(user.ID),
	}
	if user.LastSeenAt != nil {
		lastSeenAt := user.LastSeenAt.UTC()
		output.LastSeenAt = &lastSeenAt
	}
	if user.AvatarKey != nil {
		avatarURL, err := links.GetObjectLink(s.avatarsURL, *user.AvatarKey)
		if err != nil {
			return nil, fmt.Errorf("generate profile avatar URL: %w", err)
		}
		output.AvatarURL = avatarURL
	}
	if mentor != nil {
		profile, err := s.mentorProfileToOutput(mentor, services)
		if err != nil {
			return nil, err
		}
		output.MentorProfile = profile
	}

	return output, nil
}

func (s *Service) mentorProfileToOutput(mentor *domain.MentorProfile, services []domain.MentorService) (*MentorProfileOutput, error) {
	output := &MentorProfileOutput{
		Stats: &MentorStatsOutput{
			CompletedSessionsCount: mentor.Stats.CompletedSessionsCount,
			ReviewsCount:           mentor.Stats.ReviewsCount,
			RatingAverage:          mentor.Stats.RatingAverage,
		},
		Reviews:             make([]ReviewOutput, len(mentor.Reviews)),
		Headline:            mentor.Headline,
		About:               mentor.About,
		Contacts:            mentor.Contacts,
		AcceptingNewClients: mentor.AcceptingNewClients,
		Skills:              make([]SkillOutput, len(mentor.Skills)),
		HelpTopics:          append([]string{}, mentor.HelpTopics...),
		Industries:          make([]DictionaryItemOutput, len(mentor.Industries)),
		WorkExperience:      make([]WorkExperienceOutput, len(mentor.WorkExperience)),
		Services:            make([]MentorServiceOutput, len(services)),
	}
	for i, skill := range mentor.Skills {
		synonyms := skill.Synonyms
		if synonyms == nil {
			synonyms = []string{}
		}
		output.Skills[i] = SkillOutput{
			ID:       skill.ID,
			Name:     skill.Name,
			Synonyms: synonyms,
		}
	}
	for i, industry := range mentor.Industries {
		output.Industries[i] = DictionaryItemOutput{
			ID:   industry.ID,
			Name: industry.Name,
		}
	}
	for i, experience := range mentor.WorkExperience {
		item := WorkExperienceOutput{
			CompanyName: experience.CompanyName,
			Position:    experience.Position,
			StartDate:   experience.StartDate.Format("2006-01"),
			Description: experience.Description,
		}
		if experience.EndDate != nil {
			endDate := experience.EndDate.Format("2006-01")
			item.EndDate = &endDate
		}
		output.WorkExperience[i] = item
	}
	for i, service := range services {
		output.Services[i] = MentorServiceOutput{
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
		mapped, err := reviewToOutput(item, s.avatarsURL)
		if err != nil {
			return nil, err
		}
		output.Reviews[i] = *mapped
	}
	return output, nil
}

func reviewToOutput(item domain.Review, avatarsURL string) (*ReviewOutput, error) {
	author := ReviewAuthorOutput{
		ID:       item.Author.ID,
		Name:     item.Author.Name,
		LastName: item.Author.LastName,
	}
	if item.Author.DisabledAt != nil {
		author.Name = "Удалённый пользователь"
		author.LastName = ""
	} else if item.Author.AvatarKey != nil {
		avatarURL, err := links.GetObjectLink(avatarsURL, *item.Author.AvatarKey)
		if err != nil {
			return nil, fmt.Errorf("generate review author avatar URL: %w", err)
		}
		author.AvatarURL = avatarURL
	}
	return &ReviewOutput{
		ID:        item.ID,
		MentorID:  item.MentorID,
		Author:    author,
		Rating:    item.Rating,
		Text:      item.Text,
		CreatedAt: item.CreatedAt,
	}, nil
}

func patchMentorProfileToDomain(input *PatchMentorProfileInput) domain.MentorProfileChanges {
	return domain.MentorProfileChanges{
		Headline:            input.Headline,
		About:               input.About,
		AcceptingNewClients: input.AcceptingNewClients,
		HelpTopics:          input.HelpTopics,
		WorkExperience:      input.WorkExperience,
	}
}
