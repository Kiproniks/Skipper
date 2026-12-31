package review

import (
	"encoding/json"

	"skipper-backend/internal/domain"
	domainreview "skipper-backend/internal/domain/review"
)

func createToInput(userID uint, request CreateRequest) domainreview.CreateInput {
	return domainreview.CreateInput{
		UserID:         userID,
		ConsultationID: request.ConsultationID,
		Rating:         request.Rating,
		Text:           request.Text,
	}
}

func reviewToResponse(item *domainreview.ReviewOutput) ReviewResponse {
	return ReviewResponse{
		ID:       item.ID,
		MentorID: item.MentorID,
		Author: AuthorResponse{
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

func updateToInput(request UpdateRequest) (domainreview.UpdateInput, error) {
	input := domainreview.UpdateInput{
		Rating:       request.Rating,
		TextProvided: request.Text != nil,
	}
	if input.TextProvided {
		err := json.Unmarshal(request.Text, &input.Text)
		if err != nil {
			return domainreview.UpdateInput{}, &domain.FieldError{
				Err:    domain.ErrValidation,
				Fields: map[string]string{"text": "must be a string or null"},
			}
		}
	}
	return input, nil
}
