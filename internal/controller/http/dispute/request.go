package dispute

import "encoding/json"

type OpenRequest struct {
	Reason  string          `json:"reason"`
	Comment json.RawMessage `json:"comment"`
}

type UpdateRequest struct {
	Action   string  `json:"action"`
	Decision *string `json:"decision"`
	Comment  *string `json:"comment"`
}
