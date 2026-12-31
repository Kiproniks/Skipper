package consultationoffer

type CreateInput struct {
	UserID           uint   `validate:"gt=0"`
	ChatID           *int64 `validate:"required,gt=0"`
	Title            string `validate:"required,max=200"`
	Description      string `validate:"required,max=5500"`
	StartsAt         *string
	DurationMinutes  *int32 `validate:"excluded_if=ConsultationType goal,omitnil,gte=1,lte=1440"`
	Price            *int32 `validate:"omitnil,gte=0"`
	ConsultationType string `validate:"oneof=single series goal"`
	SessionsCount    *int32 `validate:"required_if=ConsultationType series,excluded_unless=ConsultationType series,omitnil,gte=2,lte=100"`
}
