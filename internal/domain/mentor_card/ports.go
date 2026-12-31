package mentorcard

import (
	"context"

	"skipper-backend/internal/domain"
)

type MentorCardRepository interface {
	List(ctx context.Context) ([]domain.MentorCard, error)
}
