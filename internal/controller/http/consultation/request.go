package consultation

import "encoding/json"

type CancelRequest struct {
	Reason string `json:"reason"`
}

type ProgressRequest struct {
	CompletedSessionsCount *int32 `json:"completed_sessions_count"`
}

type OpenDisputeRequest struct {
	Reason  string          `json:"reason"`
	Comment json.RawMessage `json:"comment"`
}
