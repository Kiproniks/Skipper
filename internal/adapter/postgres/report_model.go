package postgres

import "time"

type reportRow struct {
	ID              uint
	ReporterID      uint
	TargetType      string
	TargetID        uint
	TargetOwnerID   uint
	Reason          string
	Status          string
	AdminID         *uint
	DecisionAction  *string
	DecisionComment *string
	DecisionFields  []string
	DecidedAt       *time.Time
	CreatedAt       time.Time
}
