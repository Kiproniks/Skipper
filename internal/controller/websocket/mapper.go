package websocket

import (
	"strconv"

	"skipper-backend/internal/domain"
	domainchat "skipper-backend/internal/domain/chat"
)

func sendMessageToInput(input SendMessageRequest, userID uint) domainchat.SendMessageInput {
	return domainchat.SendMessageInput{
		UserID:          userID,
		ChatID:          strconv.FormatInt(input.ChatID, 10),
		Text:            input.Text,
		ClientMessageID: input.ClientMessageID,
	}
}

func readChatToInput(input ReadChatRequest, userID uint) domainchat.MarkReadInput {
	return domainchat.MarkReadInput{
		UserID:            userID,
		ChatID:            strconv.FormatInt(input.ChatID, 10),
		LastReadMessageID: input.LastReadMessageID,
	}
}

func messageToResponse(message domain.ChatMessage) MessageResponse {
	attachments := make([]MessageAttachmentResponse, len(message.Attachments))
	for i, file := range message.Attachments {
		attachments[i] = MessageAttachmentResponse{
			ID:          file.ID,
			Filename:    file.Filename,
			ContentType: file.ContentType,
			SizeBytes:   file.SizeBytes,
		}
	}

	var offer *ConsultationOfferResponse
	if message.Offer != nil {
		value := consultationOfferToResponse(*message.Offer)
		offer = &value
	}
	return MessageResponse{
		Attachments: attachments,
		Offer:       offer,
		ID:          message.ID,
		ChatID:      message.ChatID,
		SenderID:    message.SenderID,
		Type:        message.Type,
		Text:        message.Text,
		CreatedAt:   message.CreatedAt.UTC(),
	}
}

func readChatToResponse(state domain.ChatReadState) ReadChatResponse {
	return ReadChatResponse{
		ChatID:            state.ChatID,
		ReaderID:          state.ReaderID,
		LastReadMessageID: state.LastReadMessageID,
		UnreadCount:       state.UnreadCount,
	}
}

func consultationOfferToResponse(offer domain.ConsultationOffer) ConsultationOfferResponse {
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
	return ConsultationOfferResponse{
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

func disputeUpdatedToResponse(item domain.Dispute) DisputeUpdatedResponse {
	data := DisputeUpdatedResponse{
		DisputeID: item.ID,
		Status:    item.Status,
	}
	if item.ConsultationID != nil {
		data.TargetType = domain.DisputeConsultation
		data.TargetID = *item.ConsultationID
	} else {
		data.TargetType = domain.DisputeReview
		data.TargetID = *item.ReviewID
	}
	return data
}

func notificationToResponse(item domain.Notification) NotificationResponse {
	return NotificationResponse{
		ID:             item.ID,
		Type:           item.Type,
		ReportID:       item.ReportID,
		TargetType:     item.TargetType,
		TargetID:       item.TargetID,
		Status:         domain.ReportClosed,
		Action:         item.Action,
		Message:        item.Message,
		Fields:         item.Fields,
		ConsultationID: item.ConsultationID,
		Reason:         item.Reason,
		CanReviewAgain: item.CanReviewAgain,
		IsRead:         item.IsRead,
		CreatedAt:      item.CreatedAt,
	}
}

func notificationReadToResponse(result domain.NotificationReadResult) NotificationReadResponse {
	return NotificationReadResponse{
		Notification: notificationToResponse(result.Notification),
		UnreadCount:  result.UnreadCount,
	}
}

func notificationDeleteToResponse(result domain.NotificationDeleteResult) NotificationDeleteResponse {
	return NotificationDeleteResponse{
		NotificationID: result.NotificationID,
		UnreadCount:    result.UnreadCount,
	}
}
