package postgres

import (
	"encoding/json"
	"time"
)

type articleRow struct {
	ID               uint
	Title            string
	Content          []articleBlockRow
	CoverURL         *string
	AuthorID         uint
	AuthorName       string
	AuthorLastName   string
	AuthorAvatarKey  *string
	Visibility       string
	ModerationStatus *string
	ModerationReason *string
	ReviewID         *uint
	PublishedAt      time.Time
}

type articleBlockRow struct {
	Type  string
	Value json.RawMessage
}
