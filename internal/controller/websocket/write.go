package websocket

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	ws "github.com/gorilla/websocket"
)

func (c *connection) send(response any) {
	payload, err := json.Marshal(response)
	if err != nil {
		slog.Error("encode websocket response", "error", err)
		c.requestClose(ws.CloseInternalServerErr, "response encoding failed")
		return
	}
	c.enqueue(payload)
}

func (c *connection) enqueue(payload []byte) {
	if !time.Now().Before(c.session.AccessExpiresAt) {
		c.requestClose(statusAccessExpired, "access token expired")
		return
	}
	select {
	case <-c.done:
		return
	case <-c.closing:
		return
	default:
	}
	select {
	case c.outgoing <- payload:
	default:
		c.requestClose(ws.CloseTryAgainLater, "outgoing queue is full")
	}
}

func (c *connection) write(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case payload := <-c.outgoing:
			if ctx.Err() != nil {
				return
			}
			select {
			case <-c.closing:
				<-ctx.Done()
				return
			default:
			}
			err := c.socket.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if err != nil {
				return
			}
			err = c.socket.WriteMessage(ws.TextMessage, payload)
			if err != nil {
				return
			}
		}
	}
}
