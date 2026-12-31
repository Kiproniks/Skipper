package consultation

import (
	"encoding/json"
	"net/http"
	"time"

	"skipper-backend/internal/domain"
	domainconsultation "skipper-backend/internal/domain/consultation"
	"skipper-backend/internal/domain/dispute"

	"github.com/labstack/echo/v5"
)

func cancelToInput(request CancelRequest, id string, userID uint) domainconsultation.CancelInput {
	return domainconsultation.CancelInput{
		ID:     id,
		UserID: userID,
		Reason: request.Reason,
	}
}

func progressToInput(request ProgressRequest, id string, userID uint) domainconsultation.ProgressInput {
	return domainconsultation.ProgressInput{
		ID:                     id,
		UserID:                 userID,
		CompletedSessionsCount: request.CompletedSessionsCount,
	}
}

func listToResponse(items []domainconsultation.ConsultationOutput) ListResponse {
	response := ListResponse{
		Items: make([]ConsultationResponse, len(items)),
	}
	for i, item := range items {
		response.Items[i] = consultationToResponse(item)
	}
	return response
}

func consultationToResponse(item domainconsultation.ConsultationOutput) ConsultationResponse {
	var disputeState *DisputeStateResponse
	if item.Dispute != nil {
		disputeState = &DisputeStateResponse{
			ID:              item.Dispute.ID,
			Status:          item.Dispute.Status,
			MentorChatID:    item.Dispute.MentorChatID,
			MenteeChatID:    item.Dispute.MenteeChatID,
			Decision:        item.Dispute.Decision,
			DecisionComment: item.Dispute.DecisionComment,
		}
	}
	return ConsultationResponse{
		Dispute:                disputeState,
		ID:                     item.ID,
		Offer:                  offerToResponse(item.Offer),
		Status:                 item.Status,
		CreatedAt:              item.CreatedAt.UTC(),
		AwaitingSince:          timeToUTC(item.AwaitingSince),
		CompletedAt:            timeToUTC(item.CompletedAt),
		CancellationReason:     item.CancellationReason,
		DisputeReason:          item.DisputeReason,
		SessionsCount:          item.SessionsCount,
		CompletedSessionsCount: item.CompletedSessionsCount,
	}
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

func timeToUTC(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	result := value.UTC()
	return &result
}

func openDisputeToInput(request OpenDisputeRequest) (dispute.OpenInput, error) {
	var comment *string
	if len(request.Comment) > 0 {
		err := json.Unmarshal(request.Comment, &comment)
		if err != nil {
			return dispute.OpenInput{}, echo.NewHTTPError(http.StatusBadRequest, "invalid comment type").Wrap(err)
		}
	}
	return dispute.OpenInput{
		Reason:          request.Reason,
		Comment:         comment,
		CommentProvided: len(request.Comment) > 0,
	}, nil
}
