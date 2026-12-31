package helprequest

import (
	"time"

	"skipper-backend/internal/domain"
)

type CreateInput struct {
	UserID         uint   `validate:"gt=0"`
	Title          string `validate:"required,min=1,max=200"`
	Description    string `validate:"required,min=1,max=5500"`
	Budget         *int32 `validate:"omitnil,gte=0"`
	BudgetProvided bool   `validate:"required"`
	IndustryID     *int64 `validate:"omitnil,gt=0"`
	Deadline       *string
}

type PatchInput struct {
	ID               string
	UserID           uint    `validate:"gt=0"`
	Title            *string `validate:"omitnil,min=1,max=200"`
	Description      *string `validate:"omitnil,min=1,max=5500"`
	Budget           *int32  `validate:"omitnil,gte=0"`
	BudgetProvided   bool
	IndustryID       *int64 `validate:"omitnil,gt=0"`
	IndustryProvided bool
	Deadline         *string
	DeadlineProvided bool
	Status           *string `validate:"omitnil,oneof=closed"`
}

type HelpRequestOutput struct {
	ID          uint
	Author      AuthorOutput
	Title       string
	Description string
	Budget      *int32
	Industry    *domain.DictionaryItem
	Deadline    *time.Time
	Status      string
	CreatedAt   time.Time
}

type AuthorOutput struct {
	ID        uint
	Name      string
	LastName  string
	AvatarURL *string
}
