package helprequest

import (
	"encoding/json"
	"net/http"
	"time"

	domainhelp "skipper-backend/internal/domain/help_request"

	"github.com/labstack/echo/v5"
)

func createToInput(userID uint, request CreateRequest) (domainhelp.CreateInput, error) {
	var budget *int32
	if len(request.Budget) > 0 {
		err := json.Unmarshal(request.Budget, &budget)
		if err != nil {
			return domainhelp.CreateInput{}, echo.NewHTTPError(http.StatusBadRequest, "invalid budget type").Wrap(err)
		}
	}
	return domainhelp.CreateInput{
		UserID:         userID,
		Title:          request.Title,
		Description:    request.Description,
		Budget:         budget,
		BudgetProvided: len(request.Budget) > 0,
		IndustryID:     request.IndustryID,
		Deadline:       request.Deadline,
	}, nil
}

func patchToInput(userID uint, id string, request PatchRequest) (domainhelp.PatchInput, error) {
	var budget *int32
	if len(request.Budget) > 0 {
		err := json.Unmarshal(request.Budget, &budget)
		if err != nil {
			return domainhelp.PatchInput{}, echo.NewHTTPError(http.StatusBadRequest, "invalid budget type").Wrap(err)
		}
	}
	var industryID *int64
	if len(request.IndustryID) > 0 {
		err := json.Unmarshal(request.IndustryID, &industryID)
		if err != nil {
			return domainhelp.PatchInput{}, echo.NewHTTPError(http.StatusBadRequest, "invalid industry_id type").Wrap(err)
		}
	}
	var deadline *string
	if len(request.Deadline) > 0 {
		err := json.Unmarshal(request.Deadline, &deadline)
		if err != nil {
			return domainhelp.PatchInput{}, echo.NewHTTPError(http.StatusBadRequest, "invalid deadline type").Wrap(err)
		}
	}
	return domainhelp.PatchInput{
		UserID:           userID,
		ID:               id,
		Title:            request.Title,
		Description:      request.Description,
		Budget:           budget,
		BudgetProvided:   len(request.Budget) > 0,
		IndustryID:       industryID,
		IndustryProvided: len(request.IndustryID) > 0,
		Deadline:         deadline,
		DeadlineProvided: len(request.Deadline) > 0,
		Status:           request.Status,
	}, nil
}

func helpRequestToResponse(item domainhelp.HelpRequestOutput) HelpRequestResponse {
	var deadline *string
	if item.Deadline != nil {
		value := item.Deadline.Format(time.DateOnly)
		deadline = &value
	}
	var industry *IndustryResponse
	if item.Industry != nil {
		industry = &IndustryResponse{
			ID:   item.Industry.ID,
			Name: item.Industry.Name,
		}
	}
	return HelpRequestResponse{
		ID: item.ID,
		Author: AuthorResponse{
			ID:        item.Author.ID,
			Name:      item.Author.Name,
			LastName:  item.Author.LastName,
			AvatarURL: item.Author.AvatarURL,
		},
		Title:       item.Title,
		Description: item.Description,
		Budget:      item.Budget,
		Industry:    industry,
		Deadline:    deadline,
		Status:      item.Status,
		CreatedAt:   item.CreatedAt,
	}
}

func listToResponse(items []domainhelp.HelpRequestOutput) ListResponse {
	output := make([]HelpRequestResponse, len(items))
	for i, item := range items {
		output[i] = helpRequestToResponse(item)
	}
	return ListResponse{
		Items: output,
	}
}
