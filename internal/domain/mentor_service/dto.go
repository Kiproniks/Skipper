package mentorservice

type ServiceOutput struct {
	ID                     int32
	Title                  string
	Description            string
	SessionsCount          int32
	SessionDurationMinutes int32
	PriceAmount            int64
	Currency               string
	IsActive               bool
}

type ServicesOutput struct {
	Services []ServiceOutput
}

type CreateServiceInput struct {
	UserID                 uint   `validate:"required"`
	Title                  string `validate:"required,min=1,max=200"`
	Description            string `validate:"required,min=1,max=5500"`
	SessionsCount          int32  `validate:"gte=0"`
	SessionDurationMinutes int32  `validate:"gte=0"`
	PriceAmount            *int64 `validate:"required,gte=0"`
	Currency               string `validate:"required,oneof=RUB"`
	IsActive               *bool
}

type PatchServiceInput struct {
	UserID                 uint `validate:"required"`
	ID                     string
	Title                  *string `validate:"omitnil,min=1,max=200"`
	Description            *string `validate:"omitnil,min=1,max=5500"`
	SessionsCount          *int32  `validate:"omitnil,gte=0"`
	SessionDurationMinutes *int32  `validate:"omitnil,gte=0"`
	PriceAmount            *int64  `validate:"omitnil,gte=0"`
	Currency               *string `validate:"omitnil,oneof=RUB"`
	IsActive               *bool
}
