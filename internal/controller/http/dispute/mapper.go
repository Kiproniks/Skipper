package dispute

import (
	"encoding/json"
	"net/http"

	"skipper-backend/internal/domain"
	domaindispute "skipper-backend/internal/domain/dispute"

	"github.com/labstack/echo/v5"
)

func openToInput(request OpenRequest) (domaindispute.OpenInput, error) {
	var comment *string
	if len(request.Comment) > 0 {
		err := json.Unmarshal(request.Comment, &comment)
		if err != nil {
			return domaindispute.OpenInput{}, echo.NewHTTPError(http.StatusBadRequest, "invalid comment type").Wrap(err)
		}
	}
	return domaindispute.OpenInput{
		Reason:          request.Reason,
		Comment:         comment,
		CommentProvided: len(request.Comment) > 0,
	}, nil
}

func disputeToResponse(item domain.Dispute, userID uint) DisputeResponse {
	state := domain.DisputeStateForUser(item, userID)
	output := DisputeResponse{
		ID:              item.ID,
		Status:          item.Status,
		MentorID:        item.MentorID,
		MenteeID:        item.MenteeID,
		OpenedBy:        item.OpenedBy,
		AdminID:         item.AdminID,
		Reason:          item.Reason,
		Comment:         item.Comment,
		CreatedAt:       item.CreatedAt,
		ClosedAt:        item.ClosedAt,
		Decision:        item.Decision,
		DecisionComment: item.DecisionComment,
	}
	if item.ConsultationID != nil {
		output.TargetType = domain.DisputeConsultation
		output.TargetID = *item.ConsultationID
		output.MentorChatID = state.MentorChatID
		output.MenteeChatID = state.MenteeChatID
	} else {
		output.TargetType = domain.DisputeReview
		output.TargetID = *item.ReviewID
		output.ChatID = state.MentorChatID
	}
	return output
}

func listToResponse(items []domain.Dispute, userID uint) ListResponse {
	output := ListResponse{
		Items: make([]DisputeResponse, len(items)),
	}
	for i, item := range items {
		output.Items[i] = disputeToResponse(item, userID)
	}
	return output
}
