package mentorapplication

import (
	"context"
	"time"

	"skipper-backend/internal/domain"
)

type Repository interface {
	CheckActiveUser(ctx context.Context, userID uint) error
	Create(ctx context.Context, userID uint, industryID int64, skillIDs []int64, experience []domain.MentorApplicationExperience, applicantComment string, dateOfBirth time.Time, files domain.ApplicationFileChanges) (*domain.MentorApplication, error)
	Patch(ctx context.Context, userID uint, id uint, industryID *int64, skillIDs []int64, experience []domain.MentorApplicationExperience, applicantComment *string, dateOfBirth *time.Time, files domain.ApplicationFileChanges) (*domain.MentorApplication, error)
	Delete(ctx context.Context, userID uint, id uint) error
	StartReview(ctx context.Context, id uint, reviewerID uint) (*domain.MentorApplication, error)
	Decide(ctx context.Context, id uint, decision domain.MentorApplicationStatus, comment *string) (*domain.MentorApplication, error)
	ListByUserID(ctx context.Context, userID uint) ([]domain.MentorApplication, error)
	ListAdminCards(ctx context.Context) ([]domain.MentorApplicationCard, error)
	GetByID(ctx context.Context, id uint) (*domain.MentorApplication, error)
}
