package mentorcard

import (
	"context"
	"fmt"
)

type Service struct {
	mentorCards MentorCardRepository
	avatarsURL  string
}

func NewService(mentorCards MentorCardRepository, avatarsURL string) *Service {
	return &Service{mentorCards: mentorCards, avatarsURL: avatarsURL}
}

func (s *Service) List(ctx context.Context) (*MentorCardsOutput, error) {
	mentorCards, err := s.mentorCards.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list mentor cards: %w", err)
	}

	output := &MentorCardsOutput{Items: make([]MentorCardOutput, len(mentorCards))}
	for i, card := range mentorCards {
		item, err := s.mentorCardToOutput(card)
		if err != nil {
			return nil, err
		}
		output.Items[i] = item
	}
	return output, nil
}
