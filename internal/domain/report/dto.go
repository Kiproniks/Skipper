package report

type CreateInput struct {
	TargetType string `validate:"oneof=profile review article"`
	TargetID   *int64 `validate:"required,gt=0"`
	Reason     string `validate:"required,max=2000"`
}

type AdminFilter struct {
	Status     *string `validate:"omitnil,oneof=new in_review closed"`
	TargetType *string `validate:"omitnil,oneof=profile review article"`
}

type UpdateInput struct {
	Status   string         `validate:"oneof=in_review closed"`
	Decision *DecisionInput `validate:"required_if=Status closed,excluded_if=Status in_review"`
}

type DecisionInput struct {
	Action  string   `validate:"oneof=dismiss reset_profile_fields delete_review"`
	Comment string   `validate:"required,max=2000"`
	Fields  []string `validate:"required_if=Action reset_profile_fields,excluded_unless=Action reset_profile_fields,omitempty,min=1,max=3,unique,dive,oneof=name avatar description"`
}
