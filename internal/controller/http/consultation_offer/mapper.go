package consultationoffer

import (
	"skipper-backend/internal/domain"
	domainoffer "skipper-backend/internal/domain/consultation_offer"
)

func createToInput(request CreateRequest, userID uint) domainoffer.CreateInput {
	return domainoffer.CreateInput{
		UserID: userID, ChatID: request.ChatID, Title: request.Title, Description: request.Description,
		StartsAt: request.StartsAt, DurationMinutes: request.DurationMinutes, Price: request.Price,
		ConsultationType: request.ConsultationType, SessionsCount: request.SessionsCount,
	}
}

func listToResponse(offers []domain.ConsultationOffer) ListResponse {
	result := ListResponse{Items: make([]OfferResponse, len(offers))}
	for i, offer := range offers {
		result.Items[i] = offerToResponse(offer)
	}
	return result
}

func offerToResponse(offer domain.ConsultationOffer) OfferResponse {
	startsAt := offer.StartsAt
	if startsAt != nil {
		value := startsAt.UTC()
		startsAt = &value
	}
	decidedAt := offer.DecidedAt
	if decidedAt != nil {
		value := decidedAt.UTC()
		decidedAt = &value
	}
	return OfferResponse{
		ID:               offer.ID,
		ChatID:           offer.ChatID,
		MentorID:         offer.MentorID,
		MenteeID:         offer.MenteeID,
		Title:            offer.Title,
		Description:      offer.Description,
		StartsAt:         startsAt,
		DurationMinutes:  offer.DurationMinutes,
		Price:            offer.Price,
		ConsultationType: offer.ConsultationType,
		SessionsCount:    offer.SessionsCount,
		Status:           offer.Status,
		CreatedAt:        offer.CreatedAt.UTC(),
		DecidedAt:        decidedAt,
	}
}
