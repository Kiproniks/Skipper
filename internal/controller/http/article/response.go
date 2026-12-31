package article

import "time"

type ListResponse struct {
	Items []CardResponse `json:"items"`
}

type CardResponse struct {
	ID          uint                `json:"id"`
	Title       string              `json:"title"`
	CoverURL    *string             `json:"cover_url"`
	Author      AuthorResponse      `json:"author"`
	PublishedAt time.Time           `json:"published_at"`
	Visibility  string              `json:"visibility,omitempty"`
	Moderation  *ModerationResponse `json:"moderation,omitempty"`
}

type ArticleResponse struct {
	ID          uint                `json:"id"`
	Title       string              `json:"title"`
	Content     []BlockResponse     `json:"content"`
	CoverURL    *string             `json:"cover_url"`
	Author      AuthorResponse      `json:"author"`
	PublishedAt time.Time           `json:"published_at"`
	Visibility  string              `json:"visibility"`
	Moderation  *ModerationResponse `json:"moderation,omitempty"`
}

type AuthorResponse struct {
	ID        uint    `json:"id"`
	Name      string  `json:"name"`
	LastName  string  `json:"last_name"`
	AvatarURL *string `json:"avatar_url"`
}

type BlockResponse struct {
	Type  string `json:"type"`
	Value any    `json:"value"`
}

type ModerationResponse struct {
	Status   string `json:"status"`
	Reason   string `json:"reason"`
	ReviewID *uint  `json:"review_id,omitempty"`
}
