package article

import (
	"context"

	"skipper-backend/internal/domain"
)

type Repository interface {
	List(ctx context.Context, filter domain.ArticleFilter) ([]domain.Article, error)
	GetByID(ctx context.Context, id uint) (*domain.Article, error)
	Create(ctx context.Context, item domain.Article) (*domain.Article, error)
	Update(ctx context.Context, userID, id uint, changes domain.ArticleChanges) (*domain.Article, error)
	Delete(ctx context.Context, userID, id uint) error
}
