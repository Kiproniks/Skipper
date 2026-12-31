package websocket

import (
	"encoding/json"
	"log/slog"

	"skipper-backend/internal/domain"
)

func (r *Registry) ChatHidden(userID, chatID uint) {
	r.broadcast([]uint{userID}, EventResponse{
		Event: "chat.hidden",
		Data: ChatVisibilityResponse{
			ChatID: chatID,
		},
	})
}

func (r *Registry) ChatRestored(userID, chatID uint) {
	r.broadcast([]uint{userID}, EventResponse{
		Event: "chat.restored",
		Data: ChatVisibilityResponse{
			ChatID: chatID,
		},
	})
}

func (r *Registry) MessageCreated(participantIDs []uint, message domain.ChatMessage) {
	r.broadcast(participantIDs, EventResponse{
		Event: "message.created",
		Data: MessageCreatedResponse{
			ChatID:  message.ChatID,
			Message: messageToResponse(message),
		},
	})
}

func (r *Registry) ChatRead(participantIDs []uint, state domain.ChatReadState) {
	r.broadcast(participantIDs, EventResponse{
		Event: "chat.read",
		Data: ChatReadResponse{
			ChatID:            state.ChatID,
			ReaderID:          state.ReaderID,
			LastReadMessageID: state.LastReadMessageID,
		},
	})
}

func (r *Registry) broadcast(participantIDs []uint, event EventResponse) {
	payload, err := json.Marshal(event)
	if err != nil {
		slog.Error("encode websocket event", "error", err)
		return
	}

	r.mu.Lock()
	connections := make(map[*connection]struct{})
	for _, userID := range participantIDs {
		for connection := range r.users[userID] {
			connections[connection] = struct{}{}
		}
	}
	r.mu.Unlock()
	for connection := range connections {
		connection.enqueue(payload)
	}
}

func (r *Registry) ProposalUpdated(participantIDs []uint, offer domain.ConsultationOffer) {
	r.broadcast(participantIDs, EventResponse{
		Event: "proposal.updated",
		Data: ProposalUpdatedResponse{
			ChatID: offer.ChatID,
			Offer:  consultationOfferToResponse(offer),
		},
	})
}
