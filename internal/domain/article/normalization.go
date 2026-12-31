package article

import (
	"strconv"
	"strings"

	"skipper-backend/internal/domain"
	"skipper-backend/pkg/ids"
)

func normalizeListInput(input ListInput) (domain.ArticleFilter, error) {
	filter := domain.ArticleFilter{Limit: 20}
	fields := make(map[string]string)
	if input.MentorID != nil {
		id, err := ids.ParseInt64(*input.MentorID)
		if err != nil {
			fields["mentor_id"] = "must be a positive BIGINT ID"
		} else {
			filter.MentorID = &id
		}
	}
	if input.Limit != nil {
		value, err := strconv.Atoi(*input.Limit)
		if err != nil {
			fields["limit"] = "must be an integer between 1 and 100"
		} else {
			filter.Limit = value
		}
	}
	if input.Offset != nil {
		value, err := strconv.Atoi(*input.Offset)
		if err != nil {
			fields["offset"] = "must be a non-negative integer"
		} else {
			filter.Offset = value
		}
	}
	if input.IncludeHidden != nil {
		value, err := strconv.ParseBool(*input.IncludeHidden)
		if err != nil {
			fields["include_hidden"] = "must be a boolean"
		} else {
			filter.IncludeHidden = value
		}
	}
	if len(fields) > 0 {
		return filter, &domain.FieldError{Err: domain.ErrValidation, Fields: fields}
	}
	return filter, nil
}

func normalizeArticleTitle(title *string) *string {
	if title == nil {
		return nil
	}
	value := strings.TrimSpace(*title)
	return &value
}
