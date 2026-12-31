package dispute

type OpenInput struct {
	Reason          string  `validate:"required,min=1,max=1000"`
	Comment         *string `validate:"required_if=CommentProvided true,omitnil,min=1,max=3000"`
	CommentProvided bool
}

type UpdateInput struct {
	Action   string  `validate:"required,oneof=claim close"`
	Decision *string `validate:"required_if=Action close,excluded_if=Action claim,omitnil,oneof=upheld rejected"`
	Comment  *string `validate:"required_if=Action close,excluded_if=Action claim,omitnil,min=1,max=3000"`
}
