package domain

import "time"

const (
	HelpRequestOpen   = "open"
	HelpRequestClosed = "closed"
)

type HelpRequest struct {
	ID          uint
	Author      HelpRequestAuthor
	Title       string
	Description string
	Budget      *int32
	Industry    *DictionaryItem
	Deadline    *time.Time
	Status      string
	CreatedAt   time.Time
}

type HelpRequestAuthor struct {
	ID        uint
	Name      string
	LastName  string
	AvatarKey *string
}

type HelpRequestChanges struct {
	Title            *string
	Description      *string
	Budget           *int32
	BudgetProvided   bool
	IndustryID       *int64
	IndustryProvided bool
	Deadline         *time.Time
	DeadlineProvided bool
	Status           *string
}
