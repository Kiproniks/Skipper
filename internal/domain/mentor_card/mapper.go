package mentorcard

import (
	"fmt"

	"skipper-backend/internal/domain"
	"skipper-backend/pkg/links"
)

func (s *Service) mentorCardToOutput(card domain.MentorCard) (MentorCardOutput, error) {
	output := MentorCardOutput{
		Stats: &MentorStatsOutput{
			CompletedSessionsCount: card.Stats.CompletedSessionsCount,
			ReviewsCount:           card.Stats.ReviewsCount,
			RatingAverage:          card.Stats.RatingAverage,
		},
		ID:                  card.ID,
		Name:                card.Name,
		LastName:            card.LastName,
		Headline:            card.Headline,
		AcceptingNewClients: card.AcceptingNewClients,
		Skills:              make([]SkillOutput, len(card.Skills)),
		Industries:          make([]DictionaryItemOutput, len(card.Industries)),
	}
	if card.AvatarKey != nil {
		avatarURL, err := links.GetObjectLink(s.avatarsURL, *card.AvatarKey)
		if err != nil {
			return MentorCardOutput{}, fmt.Errorf("generate mentor card avatar URL: %w", err)
		}
		output.AvatarURL = avatarURL
	}

	for i, skill := range card.Skills {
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

	for i, industry := range card.Industries {
		output.Industries[i] = DictionaryItemOutput{
			ID:   industry.ID,
			Name: industry.Name,
		}
	}

	return output, nil
}
