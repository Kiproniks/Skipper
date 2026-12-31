package websocket

import (
	"context"
	"encoding/json"

	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/notification"
)

func (c *connection) readNotification(ctx context.Context, service *notification.Service, data json.RawMessage) (NotificationReadResponse, error) {
	var request NotificationReadRequest
	err := json.Unmarshal(data, &request)
	if err != nil {
		return NotificationReadResponse{}, commandDataError(err)
	}
	result, err := service.SetRead(ctx, c.session.UserID, notification.ReadInput{
		ID:     request.ID,
		IsRead: request.IsRead,
	})
	if err != nil {
		return NotificationReadResponse{}, err
	}
	return notificationReadToResponse(*result), nil
}

func (c *connection) deleteNotification(ctx context.Context, service *notification.Service, data json.RawMessage) (NotificationDeleteResponse, error) {
	var request NotificationDeleteRequest
	err := json.Unmarshal(data, &request)
	if err != nil {
		return NotificationDeleteResponse{}, commandDataError(err)
	}
	result, err := service.Delete(ctx, c.session.UserID, notification.DeleteInput{
		ID: request.ID,
	})
	if err != nil {
		return NotificationDeleteResponse{}, err
	}
	return notificationDeleteToResponse(*result), nil
}

func (r *Registry) NotificationCreated(userID uint, result domain.NotificationReadResult) {
	r.broadcast([]uint{userID}, EventResponse{
		Event: "notification.created",
		Data:  notificationReadToResponse(result),
	})
}

func (r *Registry) NotificationUpdated(userID uint, result domain.NotificationReadResult) {
	r.broadcast([]uint{userID}, EventResponse{
		Event: "notification.updated",
		Data:  notificationReadToResponse(result),
	})
}

func (r *Registry) NotificationDeleted(userID uint, result domain.NotificationDeleteResult) {
	r.broadcast([]uint{userID}, EventResponse{
		Event: "notification.deleted",
		Data:  notificationDeleteToResponse(result),
	})
}
