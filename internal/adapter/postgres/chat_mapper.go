package postgres

import "skipper-backend/internal/domain"

func chatReadStateToRow(state domain.ChatReadState) chatReadStateRow {
	return chatReadStateRow{
		ChatID:            state.ChatID,
		ReaderID:          state.ReaderID,
		LastReadMessageID: state.LastReadMessageID,
		UnreadCount:       state.UnreadCount,
	}
}

func chatReadStateToDomain(row chatReadStateRow) *domain.ChatReadState {
	return &domain.ChatReadState{
		ChatID:            row.ChatID,
		ReaderID:          row.ReaderID,
		LastReadMessageID: row.LastReadMessageID,
		UnreadCount:       row.UnreadCount,
	}
}

func chatMessageToRow(message domain.ChatMessage) chatMessageRow {
	return chatMessageRow{
		ID:              &message.ID,
		ChatID:          message.ChatID,
		SenderID:        &message.SenderID,
		Type:            &message.Type,
		Text:            &message.Text,
		ClientMessageID: message.ClientMessageID,
		CreatedAt:       &message.CreatedAt,
	}
}

func chatListRowToDomain(row chatListRow) domain.ChatListItem {
	return domain.ChatListItem{
		ID:        row.ID,
		CreatedAt: row.CreatedAt,
		Participant: domain.ChatParticipant{
			ID:        row.ParticipantID,
			Name:      row.ParticipantName,
			LastName:  row.ParticipantLastName,
			AvatarKey: row.ParticipantAvatar,
		},
		LastMessage: chatMessageToDomain(row.LastMessage),
		UnreadCount: row.UnreadCount,
	}
}

func chatMessageToDomain(row chatMessageRow) *domain.ChatMessage {
	if row.ID == nil {
		return nil
	}
	message := &domain.ChatMessage{
		ID:              *row.ID,
		ChatID:          row.ChatID,
		SenderID:        *row.SenderID,
		Type:            *row.Type,
		ClientMessageID: row.ClientMessageID,
		CreatedAt:       *row.CreatedAt,
		Offer:           consultationOfferToDomain(row.Offer),
	}
	if row.Text != nil {
		message.Text = *row.Text
	}
	return message
}
