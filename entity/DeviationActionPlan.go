package entity

import "time"

type DeviationActionPlan struct {
	ID                 int
	UUID               string
	DeviationRequest   DeviationRequest
	PlanType           string
	RootCause          string
	ActionPlan         string
	TargetDate         time.Time
	ImplementationDate time.Time
	Remark             string
	Status             string
	ResponsibleUser    int
	CreatedBy          int
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          string
}
