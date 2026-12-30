package entity

import "time"

type DeviationWorkflowStep struct {
	ID               int
	DeviationRequest DeviationRequest
	StepName         string
	SequenceNo       int
	Status           string
	StartedAt        time.Time
	CompletedAt      time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}
