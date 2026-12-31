package notification

type ReadInput struct {
	ID     *int64 `validate:"required,gt=0"`
	IsRead *bool  `validate:"required"`
}

type DeleteInput struct {
	ID *int64 `validate:"required,gt=0"`
}
