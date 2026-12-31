package chat

import (
	"skipper-backend/internal/domain"
	domainchat "skipper-backend/internal/domain/chat"
	"skipper-backend/internal/domain/files"
)

func attachmentDownloadToResponse(output *files.DownloadOutput) AttachmentDownloadResponse {
	return AttachmentDownloadResponse{
		DownloadURL: output.URL,
		ExpiresAt:   output.ExpiresAt,
	}
}

func sendMessageToInput(input SendMessageInput) domainchat.SendMessageInput {
	return domainchat.SendMessageInput{
		File:            input.File,
		UserID:          input.UserID,
		ChatID:          input.ChatID,
		Text:            input.Text,
		ClientMessageID: input.ClientMessageID,
	}
}

func markReadToInput(input MarkReadInput) domainchat.MarkReadInput {
	return domainchat.MarkReadInput{
		UserID:            input.UserID,
		ChatID:            input.ChatID,
		LastReadMessageID: input.LastReadMessageID,
	}
}

func markReadToResponse(state *domain.ChatReadState) MarkReadResponse {
	return MarkReadResponse{
		ChatID:            state.ChatID,
		ReaderID:          state.ReaderID,
		LastReadMessageID: state.LastReadMessageID,
		UnreadCount:       state.UnreadCount,
	}
}

func chatsToResponse(output *domainchat.ChatsOutput) ChatsResponse {
	response := ChatsResponse{
		Items: make([]ChatListItemResponse, len(output.Items)),
	}
	for i, item := range output.Items {
		response.Items[i] = ChatListItemResponse{
			ID:        item.ID,
			CreatedAt: item.CreatedAt.UTC(),
			Participant: ChatParticipantResponse{
				ID:        item.Participant.ID,
				Name:      item.Participant.Name,
				LastName:  item.Participant.LastName,
				AvatarURL: item.Participant.AvatarURL,
			},
			UnreadCount: item.UnreadCount,
		}
		if item.LastMessage != nil {
			lastMessage := chatMessageToResponse(*item.LastMessage)
			response.Items[i].LastMessage = &lastMessage
		}
	}
	return response
}

func chatHistoryToResponse(history *domain.ChatHistory) ChatHistoryResponse {
	response := ChatHistoryResponse{
		Messages: make([]ChatMessageResponse, len(history.Messages)),
		ReadState: ChatReadStateResponse{
			Self: ChatReadCursorResponse{
				LastReadMessageID: history.SelfReadMessageID,
			},
			Peer: ChatReadCursorResponse{
				LastReadMessageID: history.PeerReadMessageID,
			},
		},
		UnreadCount: history.UnreadCount,
	}
	for i, message := range history.Messages {
		response.Messages[i] = chatMessageToResponse(message)
	}
	return response
}

func chatMessageToResponse(message domain.ChatMessage) ChatMessageResponse {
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
	return ChatMessageResponse{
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
