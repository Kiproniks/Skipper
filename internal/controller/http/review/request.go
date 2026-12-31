package review

import "encoding/json"

type CreateRequest struct {
	ConsultationID *int64  `json:"consultation_id"`
	Rating         *int32  `json:"rating"`
	Text           *string `json:"text"`
}

type UpdateRequest struct {
	Rating *int32          `json:"rating"`
	Text   json.RawMessage `json:"text"`
}
