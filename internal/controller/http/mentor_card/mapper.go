package mentorcard

import domainmentorcard "skipper-backend/internal/domain/mentor_card"

func mentorCardsToResponse(mentorCards *domainmentorcard.MentorCardsOutput) MentorCardsResponse {
	response := MentorCardsResponse{Items: make([]MentorCardResponse, len(mentorCards.Items))}
	for i, card := range mentorCards.Items {
		item := MentorCardResponse{
			ID:                  card.ID,
			Name:                card.Name,
			LastName:            card.LastName,
			AvatarURL:           card.AvatarURL,
			Headline:            card.Headline,
			AcceptingNewClients: card.AcceptingNewClients,
			Skills:              make([]SkillResponse, len(card.Skills)),
			Industries:          make([]DictionaryItemResponse, len(card.Industries)),
		}

		for j, skill := range card.Skills {
			item.Skills[j] = SkillResponse{
				ID: skill.ID, Name: skill.Name, Synonyms: skill.Synonyms,
			}
		}

		for j, industry := range card.Industries {
			item.Industries[j] = DictionaryItemResponse{ID: industry.ID, Name: industry.Name}
		}
		if card.Stats != nil {
			item.Stats = &MentorStatsResponse{
				CompletedSessionsCount: card.Stats.CompletedSessionsCount,
				ReviewsCount:           card.Stats.ReviewsCount,
				RatingAverage:          card.Stats.RatingAverage,
			}
		}

		response.Items[i] = item
	}

	return response
}
