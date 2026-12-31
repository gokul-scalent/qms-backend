package apimodel

// CftAssessmentRequest is one CFT member's feasibility and risk assessment. Every field is
// optional so a draft can be saved; the service requires all of them when Submit is true.
// The acting user comes from the session, never from this body.
type CftAssessmentRequest struct {
	IsRequestFeasible    *string `json:"isRequestFeasible" binding:"omitempty,oneof=YES NO"`
	FeasibilityRemark    *string `json:"feasibilityRemark" binding:"omitempty,max=2000"`
	RiskStatus           *string `json:"riskStatus" binding:"omitempty,oneof=HIGH LOW"`
	IsValidationRequired *string `json:"isValidationRequired" binding:"omitempty,oneof=YES NO"`
	ValidationRemark     *string `json:"validationRemark" binding:"omitempty,max=2000"`
	// Submit false saves the assessment (IN_PROGRESS); true submits it as final.
	Submit bool `json:"submit"`
}

// ActionPlanRequest is a new action plan. Responsible user and department are public UUIDs.
// TargetDate and ImplementationDate use the format 2006-01-02.
// ImplementationDate, Status and Remark apply to IMPLEMENT_CAPA_PLAN rows only.
type ActionPlanRequest struct {
	PlanType                  string  `json:"planType" binding:"required,oneof=MITIGATION_PLAN PREPARE_CAPA_PLAN IMPLEMENT_CAPA_PLAN"`
	RootCause                 string  `json:"rootCause" binding:"required,max=2000"`
	ActionPlan                string  `json:"actionPlan" binding:"required,max=2000"`
	ResponsibleUserUUID       string  `json:"responsibleUserUuid" binding:"required,uuid"`
	ResponsibleDepartmentUUID string  `json:"responsibleDepartmentUuid" binding:"required,uuid"`
	TargetDate                string  `json:"targetDate" binding:"required,datetime=2006-01-02"`
	ImplementationDate        *string `json:"implementationDate" binding:"omitempty,datetime=2006-01-02"`
	Status                    *string `json:"status" binding:"omitempty,oneof=PENDING IN_PROGRESS COMPLETED"`
	Remark                    *string `json:"remark" binding:"omitempty,max=2000"`
}

// ActionPlanPatchRequest is a partial update of an action plan. A nil field was not sent.
// The plan type cannot be changed.
type ActionPlanPatchRequest struct {
	RootCause                 *string `json:"rootCause" binding:"omitempty,max=2000"`
	ActionPlan                *string `json:"actionPlan" binding:"omitempty,max=2000"`
	ResponsibleUserUUID       *string `json:"responsibleUserUuid" binding:"omitempty,uuid"`
	ResponsibleDepartmentUUID *string `json:"responsibleDepartmentUuid" binding:"omitempty,uuid"`
	TargetDate                *string `json:"targetDate" binding:"omitempty,datetime=2006-01-02"`
	ImplementationDate        *string `json:"implementationDate" binding:"omitempty,datetime=2006-01-02"`
	Status                    *string `json:"status" binding:"omitempty,oneof=PENDING IN_PROGRESS COMPLETED"`
	Remark                    *string `json:"remark" binding:"omitempty,max=2000"`
}

// ApprovalRequest is the PQ Head decision on a deviation request (step 3).
// The acting user comes from the session, never from this body.
type ApprovalRequest struct {
	IsRequestApproved string `json:"isRequestApproved" binding:"required,oneof=YES NO"`
	Remark            string `json:"remark" binding:"required,max=2000"`
}

// PlanImplementationUpdateRequest adds implementation data to an existing CFT plan.
// Only these three fields can change; the plan is addressed by its public UUID.
type PlanImplementationUpdateRequest struct {
	PlanUUID           string  `json:"planUuid" binding:"required,uuid"`
	ImplementationDate *string `json:"implementationDate" binding:"required,datetime=2006-01-02"`
	Remark             *string `json:"remark" binding:"required,max=2000"`
	Status             *string `json:"status" binding:"required,oneof=PENDING IN_PROGRESS COMPLETED"`
}

// CapaImplementationRequest is the QA Manager's CAPA implementation save (step 4).
// The acting user comes from the session, never from this body.
type CapaImplementationRequest struct {
	PlanUpdates           []PlanImplementationUpdateRequest `json:"planUpdates" binding:"omitempty,max=100,dive"`
	ImplementationPlans   []ActionPlanRequest               `json:"implementationPlans" binding:"omitempty,max=100,dive"`
	DeleteAttachmentUUIDs []string                          `json:"deleteAttachmentUuids" binding:"omitempty,max=100,dive,uuid"`
}

// EffectivenessRequest is the QA Manager's CAPA effectiveness decision (step 4).
type EffectivenessRequest struct {
	IsCapaEffective string `json:"isCapaEffective" binding:"required,oneof=YES NO"`
	Remark          string `json:"remark" binding:"required,max=2000"`
}
