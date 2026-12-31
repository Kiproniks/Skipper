package notification

import "skipper-backend/internal/domain"

func notificationToResponse(item domain.Notification) NotificationResponse {
	return NotificationResponse{
		ID:             item.ID,
		Type:           item.Type,
		ReportID:       item.ReportID,
		TargetType:     item.TargetType,
		TargetID:       item.TargetID,
		Status:         domain.ReportClosed,
		Action:         item.Action,
		Message:        item.Message,
		Fields:         item.Fields,
		ConsultationID: item.ConsultationID,
		Reason:         item.Reason,
		CanReviewAgain: item.CanReviewAgain,
		IsRead:         item.IsRead,
		CreatedAt:      item.CreatedAt,
	}
}

func listToResponse(result domain.NotificationList) ListResponse {
	response := ListResponse{
		Items:       make([]NotificationResponse, 0, len(result.Items)),
		UnreadCount: result.UnreadCount,
	}
	for _, item := range result.Items {
		response.Items = append(response.Items, notificationToResponse(item))
	}
	return response
}

func readToResponse(result domain.NotificationReadResult) ReadResponse {
	return ReadResponse{
		Notification: notificationToResponse(result.Notification),
		UnreadCount:  result.UnreadCount,
	}
}

func deleteToResponse(result domain.NotificationDeleteResult) DeleteResponse {
	return DeleteResponse{
		NotificationID: result.NotificationID,
		UnreadCount:    result.UnreadCount,
	}
}
