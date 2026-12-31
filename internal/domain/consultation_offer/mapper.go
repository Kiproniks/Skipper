package consultationoffer

import (
	"time"

	"skipper-backend/internal/domain"
)

func createToDomain(input CreateInput, startsAt *time.Time) domain.ConsultationOffer {
	return domain.ConsultationOffer{
		ChatID: uint(*input.ChatID), MentorID: input.UserID, Title: input.Title, Description: input.Description,
		StartsAt: startsAt, DurationMinutes: input.DurationMinutes, Price: input.Price,
		ConsultationType: input.ConsultationType, SessionsCount: input.SessionsCount,
	}
}
