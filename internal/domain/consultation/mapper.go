package consultation

import "skipper-backend/internal/domain"

func consultationToOutput(item domain.Consultation, userID uint) ConsultationOutput {
	var disputeState *domain.DisputeState
	if item.Dispute != nil {
		value := domain.DisputeStateForUser(*item.Dispute, userID)
		disputeState = &value
	}
	var completedSessionsCount *int32
	if item.Offer.ConsultationType == domain.ConsultationTypeSeries {
		value := item.CompletedSessionsCount
		completedSessionsCount = &value
	}
	return ConsultationOutput{
		Dispute:                disputeState,
		ID:                     item.ID,
		Offer:                  item.Offer,
		Status:                 item.Status,
		CreatedAt:              item.CreatedAt,
		AwaitingSince:          item.AwaitingSince,
		CompletedAt:            item.CompletedAt,
		CancellationReason:     item.CancellationReason,
		DisputeReason:          item.DisputeReason,
		SessionsCount:          item.Offer.SessionsCount,
		CompletedSessionsCount: completedSessionsCount,
	}
}
