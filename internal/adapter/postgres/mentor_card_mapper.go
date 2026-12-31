package postgres

import "skipper-backend/internal/domain"

func mentorCardToDomain(row mentorCardRow) domain.MentorCard {
	card := domain.MentorCard{
		Stats: domain.MentorStats{
			CompletedSessionsCount: row.CompletedSessionsCount,
			ReviewsCount:           row.ReviewsCount,
			RatingAverage:          row.RatingAverage,
		},
		ID:                  row.ID,
		Name:                row.Name,
		LastName:            row.LastName,
		AvatarKey:           row.AvatarKey,
		Headline:            row.Headline,
		AcceptingNewClients: row.AcceptingNewClients,
		Skills:              make([]domain.Skill, len(row.Skills)),
		Industries:          make([]domain.DictionaryItem, len(row.Industries)),
	}

	for i, skill := range row.Skills {
		card.Skills[i] = skillToDomain(skill)
	}

	for i, industry := range row.Industries {
		card.Industries[i] = dictionaryItemToDomain(industry)
	}

	return card
}
