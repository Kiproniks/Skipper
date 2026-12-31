package article

import (
	"encoding/json"
	"errors"
	"net/http"

	"skipper-backend/internal/domain"
	domainarticle "skipper-backend/internal/domain/article"

	"github.com/labstack/echo/v5"
)

func listToInput(userID uint, request ListRequest) domainarticle.ListInput {
	return domainarticle.ListInput{
		UserID:        userID,
		MentorID:      request.MentorID,
		Limit:         request.Limit,
		Offset:        request.Offset,
		IncludeHidden: request.IncludeHidden,
	}
}

func createToInput(userID uint, request WriteRequest) (domainarticle.CreateInput, error) {
	fields, err := decodeWriteRequest(request)
	if err != nil {
		return domainarticle.CreateInput{}, err
	}
	return domainarticle.CreateInput{
		UserID:   userID,
		Title:    fields.Title,
		Content:  blocksToInput(fields.Content),
		CoverURL: fields.CoverURL,
	}, nil
}

func patchToInput(userID uint, id string, request WriteRequest) (domainarticle.PatchInput, error) {
	fields, err := decodeWriteRequest(request)
	if err != nil {
		return domainarticle.PatchInput{}, err
	}
	return domainarticle.PatchInput{
		ID:              id,
		UserID:          userID,
		Title:           fields.Title,
		Content:         blocksToInput(fields.Content),
		CoverURL:        fields.CoverURL,
		TitleProvided:   len(request.Title) > 0,
		ContentProvided: len(request.Content) > 0,
		CoverProvided:   len(request.CoverURL) > 0,
	}, nil
}

func decodeWriteRequest(request WriteRequest) (ArticleInput, error) {
	var input ArticleInput
	for _, field := range []struct {
		name   string
		value  json.RawMessage
		target any
	}{
		{"title", request.Title, &input.Title},
		{"content", request.Content, &input.Content},
		{"cover_url", request.CoverURL, &input.CoverURL},
	} {
		if len(field.value) == 0 {
			continue
		}
		err := json.Unmarshal(field.value, field.target)
		if err != nil {
			var typeError *json.UnmarshalTypeError
			if errors.As(err, &typeError) {
				if typeError.Field == "" {
					typeError.Field = field.name
				} else {
					typeError.Field = field.name + "." + typeError.Field
				}
			}
			return input, echo.NewHTTPError(http.StatusBadRequest, "invalid JSON field type").Wrap(err)
		}
	}
	return input, nil
}

func blocksToInput(blocks []BlockRequest) []domainarticle.BlockInput {
	if blocks == nil {
		return nil
	}
	input := make([]domainarticle.BlockInput, len(blocks))
	for i, block := range blocks {
		input[i] = domainarticle.BlockInput{Type: block.Type, Value: block.Value}
	}
	return input
}

func authorToResponse(author domainarticle.AuthorOutput) AuthorResponse {
	return AuthorResponse{ID: author.ID, Name: author.Name, LastName: author.LastName, AvatarURL: author.AvatarURL}
}

func moderationToResponse(moderation *domain.ArticleModeration) *ModerationResponse {
	if moderation == nil {
		return nil
	}
	return &ModerationResponse{Status: moderation.Status, Reason: moderation.Reason, ReviewID: moderation.ReviewID}
}

func articleToResponse(item *domainarticle.ArticleOutput) ArticleResponse {
	blocks := make([]BlockResponse, len(item.Content))
	for i, block := range item.Content {
		blocks[i] = BlockResponse{Type: block.Type, Value: block.Text}
		if block.Type == domain.ArticleList {
			blocks[i].Value = block.Items
		}
	}
	return ArticleResponse{
		ID:          item.ID,
		Title:       item.Title,
		Content:     blocks,
		CoverURL:    item.CoverURL,
		Author:      authorToResponse(item.Author),
		PublishedAt: item.PublishedAt,
		Visibility:  item.Visibility,
		Moderation:  moderationToResponse(item.Moderation),
	}
}

func listToResponse(output *domainarticle.ListOutput) ListResponse {
	items := make([]CardResponse, len(output.Items))
	for i, item := range output.Items {
		items[i] = CardResponse{
			ID:          item.ID,
			Title:       item.Title,
			CoverURL:    item.CoverURL,
			Author:      authorToResponse(item.Author),
			PublishedAt: item.PublishedAt,
			Visibility:  item.Visibility,
			Moderation:  moderationToResponse(item.Moderation),
		}
	}
	return ListResponse{Items: items}
}
