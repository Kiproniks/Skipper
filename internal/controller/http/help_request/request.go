package helprequest

import "encoding/json"

type CreateRequest struct {
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Budget      json.RawMessage `json:"budget"`
	IndustryID  *int64          `json:"industry_id"`
	Deadline    *string         `json:"deadline"`
}

type PatchRequest struct {
	Title       *string         `json:"title"`
	Description *string         `json:"description"`
	Budget      json.RawMessage `json:"budget"`
	IndustryID  json.RawMessage `json:"industry_id"`
	Deadline    json.RawMessage `json:"deadline"`
	Status      *string         `json:"status"`
}
