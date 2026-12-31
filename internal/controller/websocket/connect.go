package websocket

import (
	"context"
	"errors"
	"net/http"
	"time"

	"skipper-backend/internal/domain"
	domainauth "skipper-backend/internal/domain/auth"

	ws "github.com/gorilla/websocket"
	"github.com/labstack/echo/v5"
)

func (h *Handler) Connect(c *echo.Context) error {
	err := h.checkOrigin(c.Request())
	if err != nil {
		return err
	}
	err = checkUpgrade(c.Request())
	if err != nil {
		return err
	}

	session, err := h.service.OpenWebSocket(c.Request().Context(), domainauth.OpenWebSocketInput{
		Ticket: c.QueryParam("ticket"),
	})
	if err != nil {
		return err
	}

	upgrader := ws.Upgrader{
		HandshakeTimeout: 5 * time.Second,
		CheckOrigin: func(request *http.Request) bool {
			return h.checkOrigin(request) == nil
		},
		Error: func(_ http.ResponseWriter, _ *http.Request, status int, reason error) {
			c.Echo().HTTPErrorHandler(c, echo.NewHTTPError(status, http.StatusText(status)).Wrap(reason))
		},
	}
	socket, err := upgrader.Upgrade(c.Response(), c.Request(), c.Response().Header())
	if err != nil {
		c.Logger().Error("websocket upgrade failed")
		return nil
	}
	defer socket.Close()
	response, _ := echo.UnwrapResponse(c.Response())
	if response != nil {
		response.Status = http.StatusSwitchingProtocols
		response.Committed = true
	}

	connection := newConnection(socket, *session)
	if !h.connections.add(connection) {
		_ = connection.writeClose(ws.CloseGoingAway, "server stopping")
		return nil
	}
	defer h.connections.remove(connection)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	expiresAt, err := h.service.CheckWebSocketSession(ctx, domainauth.WebSocketSessionInput{
		UserID:    session.UserID,
		SessionID: session.SessionID,
	})
	cancel()
	if err != nil {
		status := ws.CloseInternalServerErr
		reason := "session check failed"
		if errors.Is(err, domain.ErrUnauthorized) {
			status = statusSessionRevoked
			reason = "session ended"
		} else {
			c.Logger().Error("check websocket session after upgrade", "error", err)
		}
		_ = connection.writeClose(status, reason)
		return nil
	}

	h.connections.activate(connection)
	connection.run(h, expiresAt)
	return nil
}
