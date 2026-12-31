package postgres

import "skipper-backend/internal/domain"

func websocketTicketToRow(ticket domain.WebSocketTicket) websocketTicketRow {
	return websocketTicketRow{
		TokenHash:       ticket.TokenHash,
		SessionID:       ticket.SessionID,
		AccessExpiresAt: ticket.AccessExpiresAt,
		ExpiresAt:       ticket.ExpiresAt,
	}
}

func websocketTicketToDomain(row websocketTicketRow) domain.WebSocketTicket {
	return domain.WebSocketTicket{
		TokenHash:       row.TokenHash,
		SessionID:       row.SessionID,
		AccessExpiresAt: row.AccessExpiresAt,
		ExpiresAt:       row.ExpiresAt,
	}
}

func websocketSessionToDomain(row websocketSessionRow) domain.WebSocketSession {
	return domain.WebSocketSession{
		UserID:           row.UserID,
		SessionID:        row.SessionID,
		AccessExpiresAt:  row.AccessExpiresAt,
		SessionExpiresAt: row.SessionExpiresAt,
	}
}
