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
	// Filled by the detail read only. The responsible department is not stored (OQ 5, OQ 8).
	ResponsibleUserUUID string
	ResponsibleUserName string
}

// ActionPlanInput is a new action plan before it is stored.
// Responsible user and department are carried as UUIDs and resolved by the service.
type ActionPlanInput struct {
	PlanType                  string
	RootCause                 string
	ActionPlan                string
	ResponsibleUserUUID       string
	ResponsibleDepartmentUUID string
	TargetDate                time.Time
	// Used by IMPLEMENT_CAPA_PLAN rows only.
	ImplementationDate *time.Time
	Status             string
	Remark             string
}

// ActionPlanPatch is a partial update of an action plan. Nil means "not sent".
type ActionPlanPatch struct {
	RootCause                 *string
	ActionPlan                *string
	ResponsibleUserUUID       *string
	ResponsibleDepartmentUUID *string
	TargetDate                *time.Time
	ImplementationDate        *time.Time
	Status                    *string
	Remark                    *string
}
