package websocket

import "skipper-backend/internal/domain"

func (r *Registry) DisputeUpdated(item domain.Dispute) {
	data := disputeUpdatedToResponse(item)
	participants := []uint{item.MentorID}
	if item.MenteeID != nil {
		participants = append(participants, *item.MenteeID)
	}
	if item.AdminID != nil {
		participants = append(participants, *item.AdminID)
	}
	r.broadcast(participants, EventResponse{
		Event: "dispute.updated",
		Data:  data,
	})
}
