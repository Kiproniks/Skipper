package consultationoffer

import (
	"skipper-backend/internal/domain"
	"strings"
	"time"
)

func normalizeCreateInput(input *CreateInput) (*time.Time, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	if input.ConsultationType == "" {
		input.ConsultationType = domain.ConsultationTypeSingle
	}
	if input.StartsAt == nil {
		return nil, nil
	}
	value := strings.TrimSpace(*input.StartsAt)
	input.StartsAt = &value
	startsAt, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return nil, &domain.FieldError{Err: domain.ErrValidation, Fields: map[string]string{"starts_at": "must be an RFC3339 timestamp"}}
	}
	startsAt = startsAt.UTC()
	return &startsAt, nil
}
