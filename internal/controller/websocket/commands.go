package websocket

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"
	"unicode/utf8"

	"skipper-backend/internal/controller/apierror"
	"skipper-backend/internal/domain"
	domainauth "skipper-backend/internal/domain/auth"
	domainchat "skipper-backend/internal/domain/chat"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

var errCommandRateLimited = echo.ErrTooManyRequests

func commandRequestID(payload []byte) *string {
	var request struct {
		RequestID json.RawMessage `json:"request_id"`
	}
	err := json.Unmarshal(payload, &request)
	if err != nil {
		return nil
	}
	var id string
	err = json.Unmarshal(request.RequestID, &id)
	if err != nil || len(id) != 36 {
		return nil
	}
	err = uuid.Validate(id)
	if err != nil {
		return nil
	}
	return &id
}

func (c *connection) processCommands(ctx context.Context, handler *Handler) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-c.closing:
			return
		case payload := <-c.commands:
			if ctx.Err() != nil {
				return
			}
			select {
			case <-c.closing:
				return
			default:
			}
			if !time.Now().Before(c.session.AccessExpiresAt) {
				c.requestClose(statusAccessExpired, "access token expired")
				return
			}
			commandCtx, cancel := context.WithDeadline(ctx, minTime(time.Now().Add(10*time.Second), c.session.AccessExpiresAt))
			c.handleCommand(commandCtx, handler, payload)
			cancel()
		}
	}
}

func minTime(first, second time.Time) time.Time {
	if first.Before(second) {
		return first
	}
	return second
}

func (c *connection) handleCommand(ctx context.Context, handler *Handler, payload []byte) {
	requestID := commandRequestID(payload)
	var request CommandRequest
	err := json.Unmarshal(payload, &request)
	if err != nil || !utf8.Valid(payload) {
		c.commandFailed(requestID, echo.ErrBadRequest)
		return
	}
	if requestID == nil {
		c.commandFailed(nil, &domain.FieldError{
			Err:    domain.ErrValidation,
			Fields: map[string]string{"request_id": "must be a UUID"},
		})
		return
	}
	switch request.Event {
	case "message.send", "chat.read", "notification.read", "notification.delete":
	default:
		c.commandFailed(requestID, echo.ErrBadRequest)
		return
	}
	_, err = handler.service.CheckWebSocketSession(ctx, domainauth.WebSocketSessionInput{
		UserID:    c.session.UserID,
		SessionID: c.session.SessionID,
	})
	if err != nil {
		c.commandFailed(requestID, err)
		if errors.Is(err, domain.ErrUnauthorized) {
			c.requestClose(statusSessionRevoked, "session ended")
		}
		return
	}

	var data any
	switch request.Event {
	case "message.send":
		data, err = c.sendMessage(ctx, handler.chats, request.Data)
	case "chat.read":
		data, err = c.readChat(ctx, handler.chats, request.Data)
	case "notification.read":
		data, err = c.readNotification(ctx, handler.notifications, request.Data)
	case "notification.delete":
		data, err = c.deleteNotification(ctx, handler.notifications, request.Data)
	}
	if err != nil {
		c.commandFailed(requestID, err)
		return
	}
	c.send(CommandSucceededResponse{
		Event:     "command.succeeded",
		RequestID: *requestID,
		Data:      data,
	})
}

func (c *connection) sendMessage(ctx context.Context, chats *domainchat.Service, data json.RawMessage) (SendMessageResponse, error) {
	var request SendMessageRequest
	err := json.Unmarshal(data, &request)
	if err != nil {
		return SendMessageResponse{}, commandDataError(err)
	}
	message, created, err := chats.SendMessage(ctx, sendMessageToInput(request, c.session.UserID))
	if err != nil {
		return SendMessageResponse{}, err
	}
	result := "existing"
	if created {
		result = "created"
	}
	return SendMessageResponse{ChatID: message.ChatID, Result: result, Message: messageToResponse(*message)}, nil
}

func (c *connection) readChat(ctx context.Context, chats *domainchat.Service, data json.RawMessage) (ReadChatResponse, error) {
	var request ReadChatRequest
	err := json.Unmarshal(data, &request)
	if err != nil {
		return ReadChatResponse{}, commandDataError(err)
	}
	state, _, err := chats.MarkRead(ctx, readChatToInput(request, c.session.UserID))
	if err != nil {
		return ReadChatResponse{}, err
	}
	return readChatToResponse(*state), nil
}

func commandDataError(err error) error {
	field := "data"
	var typeError *json.UnmarshalTypeError
	if errors.As(err, &typeError) && typeError.Field != "" {
		field = typeError.Field
	}
	return &domain.FieldError{Err: domain.ErrValidation, Fields: map[string]string{field: "invalid value"}}
}

func (c *connection) commandFailed(requestID *string, err error) {
	status, details := apierror.FromError(err)
	if status >= 500 {
		slog.Error("websocket command failed", "error", err)
	}
	if details.Fields["id"] != "" {
		fields := make(map[string]string, len(details.Fields))
		for field, message := range details.Fields {
			if field == "id" {
				field = "chat_id"
			}
			fields[field] = message
		}
		details.Fields = fields
	}
	c.send(CommandFailedResponse{Event: "command.failed", RequestID: requestID, Error: details})
}
