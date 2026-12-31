package chat

import (
	"fmt"

	"skipper-backend/internal/domain"
	"skipper-backend/pkg/links"
)

func sendMessageToDomain(chatID uint, input SendMessageInput) domain.ChatMessage {
	return domain.ChatMessage{
		ChatID:          chatID,
		SenderID:        input.UserID,
		Type:            "text",
		Text:            input.Text,
		ClientMessageID: &input.ClientMessageID,
	}
}

func markReadToDomain(chatID uint, input MarkReadInput) domain.ChatReadState {
	return domain.ChatReadState{
		ChatID:            chatID,
		ReaderID:          input.UserID,
		LastReadMessageID: uint(*input.LastReadMessageID),
	}
}

func (s *Service) chatListItemToOutput(item domain.ChatListItem) (ChatListItemOutput, error) {
	participant := ParticipantOutput{
		ID:       item.Participant.ID,
		Name:     item.Participant.Name,
		LastName: item.Participant.LastName,
	}
	if item.Participant.AvatarKey != nil {
		avatarURL, err := links.GetObjectLink(s.avatarsURL, *item.Participant.AvatarKey)
		if err != nil {
			return ChatListItemOutput{}, fmt.Errorf("generate chat participant avatar URL: %w", err)
		}
		participant.AvatarURL = avatarURL
	}

	return ChatListItemOutput{
		ID:          item.ID,
		CreatedAt:   item.CreatedAt,
		Participant: participant,
		LastMessage: item.LastMessage,
		UnreadCount: item.UnreadCount,
	}, nil
}
