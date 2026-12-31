package domain

import "time"

const (
	ArticlePublished        = "published"
	ArticleHidden           = "hidden"
	ArticleChangesRequested = "changes_requested"
	ArticlePendingReview    = "pending_review"
	ArticleHeading          = "heading"
	ArticleParagraph        = "paragraph"
	ArticleList             = "list"
	ArticleImage            = "image"
	ArticleCode             = "code"
)

type Article struct {
	ID          uint
	Title       string
	Content     []ArticleBlock
	CoverURL    *string
	Author      ArticleAuthor
	Visibility  string
	Moderation  *ArticleModeration
	PublishedAt time.Time
}

type ArticleAuthor struct {
	ID        uint
	Name      string
	LastName  string
	AvatarKey *string
}

type ArticleBlock struct {
	Type  string
	Text  string
	Items []string
}

type ArticleModeration struct {
	Status   string
	Reason   string
	ReviewID *uint
}

type ArticleFilter struct {
	MentorID      *int64 `validate:"omitnil,gt=0"`
	Limit         int    `validate:"gte=1,lte=100"`
	Offset        int    `validate:"gte=0"`
	IncludeHidden bool
}

type ArticleChanges struct {
	Title         *string
	Content       []ArticleBlock
	CoverURL      *string
	CoverProvided bool
}
