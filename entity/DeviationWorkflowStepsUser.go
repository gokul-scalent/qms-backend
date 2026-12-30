package entity

import "time"

type DeviationWorkflowStepsUser struct {
	ID                     int
	DeviationWorkflowSteps DeviationWorkflowStep
	AssignedUserID         int
	Status                 string
	AssignedAt             time.Time
	CompletedAt            time.Time
	CreatedAt              time.Time
	UpdatedAt              time.Time
}
