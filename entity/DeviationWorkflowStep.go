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

// StepAssignment names the user a workflow transition has just assigned a new PENDING step to.
// A zero UserID means no new assignment was created (for example a draft save, a NO decision,
// or a step that is still waiting for other members).
type StepAssignment struct {
	StepName string
	UserID   int
}
