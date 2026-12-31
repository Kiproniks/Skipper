package helprequest

import "time"

type HelpRequestResponse struct {
	ID          uint              `json:"id"`
	Author      AuthorResponse    `json:"author"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Budget      *int32            `json:"budget"`
	Industry    *IndustryResponse `json:"industry"`
	Deadline    *string           `json:"deadline"`
	Status      string            `json:"status"`
	CreatedAt   time.Time         `json:"created_at"`
}

type IndustryResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type AuthorResponse struct {
	ID        uint    `json:"id"`
	Name      string  `json:"name"`
	LastName  string  `json:"last_name"`
	AvatarURL *string `json:"avatar_url"`
}

type ListResponse struct {
	Items []HelpRequestResponse `json:"items"`
}
