package auth

import domainauth "skipper-backend/internal/domain/auth"

func websocketTicketToResponse(output domainauth.WebSocketTicketOutput) WebSocketTicketResponse {
	return WebSocketTicketResponse{
		Ticket:    output.Ticket,
		ExpiresIn: output.ExpiresIn,
	}
}
