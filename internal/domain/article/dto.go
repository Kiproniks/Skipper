package article

import (
	"time"

	"skipper-backend/internal/domain"
)

type ListInput struct {
	UserID        uint
	MentorID      *string
	Limit         *string
	Offset        *string
	IncludeHidden *string
}

type CreateInput struct {
	UserID   uint         `validate:"gt=0"`
	Title    *string      `validate:"required,min=1,max=200"`
	Content  []BlockInput `validate:"required,min=1,dive"`
	CoverURL *string      `validate:"omitnil,http_url"`
}

type PatchInput struct {
	ID              string
	UserID          uint         `validate:"gt=0"`
	Title           *string      `validate:"required_if=TitleProvided true,omitnil,min=1,max=200"`
	Content         []BlockInput `validate:"required_if=ContentProvided true,omitnil,min=1,dive"`
	CoverURL        *string      `validate:"omitnil,http_url"`
	TitleProvided   bool
	ContentProvided bool
	CoverProvided   bool
}

type BlockInput struct {
	Type  string `validate:"required,oneof=heading paragraph list image code"`
	Value any    `validate:"required"`
}

type ArticleOutput struct {
	ID          uint
	Title       string
	Content     []domain.ArticleBlock
	CoverURL    *string
	Author      AuthorOutput
	Visibility  string
	Moderation  *domain.ArticleModeration
	PublishedAt time.Time
}

type ListOutput struct {
	Items []CardOutput
}

type CardOutput struct {
	ID          uint
	Title       string
	CoverURL    *string
	Author      AuthorOutput
	Visibility  string
	Moderation  *domain.ArticleModeration
	PublishedAt time.Time
}

type AuthorOutput struct {
	ID        uint
	Name      string
	LastName  string
	AvatarURL *string
}
