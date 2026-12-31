package report

type CreateRequest struct {
	TargetType string `json:"target_type"`
	TargetID   *int64 `json:"target_id"`
	Reason     string `json:"reason"`
}

type AdminListRequest struct {
	Status     *string `query:"status" json:"-"`
	TargetType *string `query:"target_type" json:"-"`
}

type UpdateRequest struct {
	Status   string           `json:"status"`
	Decision *DecisionRequest `json:"decision"`
}

type DecisionRequest struct {
	Action  string   `json:"action"`
	Comment string   `json:"comment"`
	Fields  []string `json:"fields"`
}
