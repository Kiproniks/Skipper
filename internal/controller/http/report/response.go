package report

import "time"

type ReceiptResponse struct {
	ID        uint      `json:"id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type SummaryResponse struct {
	ReceiptResponse
	TargetType string `json:"target_type"`
	TargetID   uint   `json:"target_id"`
}

type ListResponse struct {
	Items []SummaryResponse `json:"items"`
}

type DetailsResponse struct {
	SummaryResponse
	Reason   string            `json:"reason"`
	Decision *DecisionResponse `json:"decision"`
}

type DecisionResponse struct {
	Action    string    `json:"action"`
	Comment   string    `json:"comment"`
	DecidedAt time.Time `json:"decided_at"`
}

type AdminSummaryResponse struct {
	SummaryResponse
	AdminID *uint `json:"admin_id"`
}

type AdminListResponse struct {
	Items []AdminSummaryResponse `json:"items"`
}

type AdminDetailsResponse struct {
	AdminSummaryResponse
	ReporterID uint                   `json:"reporter_id"`
	Reason     string                 `json:"reason"`
	Decision   *AdminDecisionResponse `json:"decision"`
}

type AdminDecisionResponse struct {
	DecisionResponse
	AdminID uint     `json:"admin_id"`
	Fields  []string `json:"fields,omitempty"`
}
