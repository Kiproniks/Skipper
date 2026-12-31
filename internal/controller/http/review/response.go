package review

import "time"

type ReviewResponse struct {
	ID        uint           `json:"id"`
	MentorID  uint           `json:"mentor_id"`
	Author    AuthorResponse `json:"author"`
	Rating    int32          `json:"rating"`
	Text      *string        `json:"text"`
	CreatedAt time.Time      `json:"created_at"`
}

type AuthorResponse struct {
	ID        uint    `json:"id"`
	Name      string  `json:"name"`
	LastName  string  `json:"last_name"`
	AvatarURL *string `json:"avatar_url"`
}
