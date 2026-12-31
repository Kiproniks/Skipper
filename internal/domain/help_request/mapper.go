package helprequest

import (
	"fmt"
	"time"

	"skipper-backend/internal/domain"
	"skipper-backend/pkg/links"
)

func createToDomain(input CreateInput, deadline *time.Time) domain.HelpRequest {
	var industry *domain.DictionaryItem
	if input.IndustryID != nil {
		industry = &domain.DictionaryItem{
			ID: uint(*input.IndustryID),
		}
	}
	return domain.HelpRequest{
		Author: domain.HelpRequestAuthor{
			ID: input.UserID,
		},
		Title:       input.Title,
		Description: input.Description,
		Budget:      input.Budget,
		Industry:    industry,
		Deadline:    deadline,
	}
}

func patchToChanges(input PatchInput, deadline *time.Time) domain.HelpRequestChanges {
	return domain.HelpRequestChanges{
		Title:            input.Title,
		Description:      input.Description,
		Budget:           input.Budget,
		BudgetProvided:   input.BudgetProvided,
		IndustryID:       input.IndustryID,
		IndustryProvided: input.IndustryProvided,
		Deadline:         deadline,
		DeadlineProvided: input.DeadlineProvided,
		Status:           input.Status,
	}
}

func helpRequestToOutput(item domain.HelpRequest, avatarsURL string) (*HelpRequestOutput, error) {
	var avatarURL *string
	if item.Author.AvatarKey != nil {
		var err error
		avatarURL, err = links.GetObjectLink(avatarsURL, *item.Author.AvatarKey)
		if err != nil {
			return nil, fmt.Errorf("generate help request author avatar URL: %w", err)
		}
	}
	return &HelpRequestOutput{
		ID: item.ID,
		Author: AuthorOutput{
			ID:        item.Author.ID,
			Name:      item.Author.Name,
			LastName:  item.Author.LastName,
			AvatarURL: avatarURL,
		},
		Title:       item.Title,
		Description: item.Description,
		Budget:      item.Budget,
		Industry:    item.Industry,
		Deadline:    item.Deadline,
		Status:      item.Status,
		CreatedAt:   item.CreatedAt,
	}, nil
}
