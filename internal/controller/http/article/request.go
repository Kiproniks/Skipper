package article

import "encoding/json"

type ListRequest struct {
	MentorID      *string `query:"mentor_id"`
	Limit         *string `query:"limit"`
	Offset        *string `query:"offset"`
	IncludeHidden *string `query:"include_hidden"`
}

type WriteRequest struct {
	Title    json.RawMessage `json:"title"`
	Content  json.RawMessage `json:"content"`
	CoverURL json.RawMessage `json:"cover_url"`
}

type ArticleInput struct {
	Title    *string        `json:"title"`
	Content  []BlockRequest `json:"content"`
	CoverURL *string        `json:"cover_url"`
}

type BlockRequest struct {
	Type  string `json:"type"`
	Value any    `json:"value"`
}
