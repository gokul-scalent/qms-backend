package entity

import (
	"strings"
	"time"

	"github.com/scalent.io/qms-backend/entity/commonConstants"
)

// FieldError names one invalid or missing field and why.
type FieldError struct {
	Field string
	Msg   string
}

const (
	fieldMsgRequired    = "is required"
	fieldMsgInvalid     = "is invalid"
	fieldMsgDrawingNeed = "at least one specification/drawing reference attachment is required"
)

// SubmissionErrors reports the required fields that are empty or invalid when the request is submitted,
// and a missing drawing when drawingCount is zero or less. Part and serial number are read from
// Product.PartNo and Product.ProductSerialNo, which the caller must set to the final value
// (product value, or the value supplied in the body when the product value is empty).
// An empty result means the request may be submitted.
func (d DeviationRequest) SubmissionErrors(drawingCount int) []FieldError {
	var errs []FieldError
	req := func(field, value string) {
		if strings.TrimSpace(value) == "" {
			errs = append(errs, FieldError{Field: field, Msg: fieldMsgRequired})
		}
	}

	switch d.Type {
	case commonConstants.DEVIATION_TYPE_DESIGN, commonConstants.DEVIATION_TYPE_SUPPLIER,
		commonConstants.DEVIATION_TYPE_RAW_MATERIAL, commonConstants.DEVIATION_TYPE_PROCESS,
		commonConstants.DEVIATION_TYPE_OTHER:
	case "":
		errs = append(errs, FieldError{Field: commonConstants.DEVIATION_FIELD_TYPE, Msg: fieldMsgRequired})
	default:
		errs = append(errs, FieldError{Field: commonConstants.DEVIATION_FIELD_TYPE, Msg: fieldMsgInvalid})
	}
	req(commonConstants.DEVIATION_FIELD_DESCRIPTION, d.Description)
	if d.Plant.ID == 0 && d.Plant.UUID == "" {
		errs = append(errs, FieldError{Field: commonConstants.DEVIATION_FIELD_PLANT, Msg: fieldMsgRequired})
	}
	if d.BuID == 0 {
		errs = append(errs, FieldError{Field: commonConstants.DEVIATION_FIELD_BUSINESS_UNIT, Msg: fieldMsgRequired})
	}
	switch d.Criticality {
	case commonConstants.DEVIATION_CRITICALITY_CRITICAL, commonConstants.DEVIATION_CRITICALITY_NON_CRITICAL:
	case "":
		errs = append(errs, FieldError{Field: commonConstants.DEVIATION_FIELD_CRITICALITY, Msg: fieldMsgRequired})
	default:
		errs = append(errs, FieldError{Field: commonConstants.DEVIATION_FIELD_CRITICALITY, Msg: fieldMsgInvalid})
	}
	if d.Product.ID == 0 && d.Product.UUID == "" {
		errs = append(errs, FieldError{Field: commonConstants.DEVIATION_FIELD_PRODUCT, Msg: fieldMsgRequired})
	}
	partNo := ""
	if d.Product.PartNo != nil {
		partNo = *d.Product.PartNo
	}
	req(commonConstants.DEVIATION_FIELD_PART_NO, partNo)
	req(commonConstants.DEVIATION_FIELD_SERIAL_NO, d.Product.ProductSerialNo)
	req(commonConstants.DEVIATION_FIELD_AFFECTED_QUANTITY, d.AffectedQuantity)
	req(commonConstants.DEVIATION_FIELD_REQUIRED_CONDITION, d.RequiredCondition)
	req(commonConstants.DEVIATION_FIELD_ACTUAL_DEVIATION, d.ActualDeviation)
	req(commonConstants.DEVIATION_FIELD_REASON, d.ReasonForRequest)
	req(commonConstants.DEVIATION_FIELD_POTENTIAL_IMPACT, d.PotentialImpact)
	req(commonConstants.DEVIATION_FIELD_REFERENCE_COMMENT, d.ReferenceComment)
	if drawingCount <= 0 {
		errs = append(errs, FieldError{Field: commonConstants.DEVIATION_FIELD_DRAWING, Msg: fieldMsgDrawingNeed})
	}
	return errs
}

// ShouldFillProductField reports whether a product part/serial value should be written to the products row:
// only when the stored value is empty and a non-empty value was supplied. A non-empty stored value is never replaced.
func ShouldFillProductField(stored, supplied string) bool {
	return strings.TrimSpace(stored) == "" && strings.TrimSpace(supplied) != ""
}

// Messages returned by StepWriteConflict.
const (
	StepWriteConflictRequestClosed = "request is not open for changes"
	StepWriteConflictStepClosed    = "workflow step is not open for changes"
	StepWriteConflictUserDone      = "your action on this step is already recorded"
)

// StepWriteConflict is the pure write guard shared by the service and the repo. It returns "" when
// a write may proceed, otherwise the 409 message: the request must be SUBMITTED, the step PENDING
// or IN_PROGRESS, and the step-user record neither COMPLETED nor REJECTED.
func StepWriteConflict(reqStatus, stepStatus, userStatus string) string {
	if reqStatus != commonConstants.DEVIATION_REQUEST_STATUS_SUBMITTED {
		return StepWriteConflictRequestClosed
	}
	if stepStatus != commonConstants.STEP_STATUS_PENDING && stepStatus != commonConstants.STEP_STATUS_IN_PROGRESS {
		return StepWriteConflictStepClosed
	}
	if userStatus == commonConstants.STEP_USER_STATUS_COMPLETED || userStatus == commonConstants.STEP_USER_STATUS_REJECTED {
		return StepWriteConflictUserDone
	}
	return ""
}

// StepShouldClose reports whether a workflow step can close: the list is non-empty
// and every step-user status is COMPLETED. It is shared by the service and the repo.
func StepShouldClose(userStatuses []string) bool {
	if len(userStatuses) == 0 {
		return false
	}
	for _, s := range userStatuses {
		if s != commonConstants.STEP_USER_STATUS_COMPLETED {
			return false
		}
	}
	return true
}

// PlantBUChangeRejected reports whether a plant/business unit change must be rejected: the request is no longer
// DRAFT and a supplied (non-nil) value differs from the stored one. Omitted (nil) or equal values are allowed.
// T is the identifier type in use (int IDs or string UUIDs).
func PlantBUChangeRejected[T comparable](status string, storedPlant, storedBU T, newPlant, newBU *T) bool {
	if status == commonConstants.DEVIATION_REQUEST_STATUS_DRAFT {
		return false
	}
	return (newPlant != nil && *newPlant != storedPlant) || (newBU != nil && *newBU != storedBU)
}

// DeviationRequestPatch carries a partial update. A nil field means "not sent" and the column is left unchanged.
// Status is intentionally absent: status transitions belong to the workflow, not to a field patch.
type DeviationRequestPatch struct {
	Type        *string
	Description *string
	Criticality *string
	// PlantUUID, BuUUID and ProductUUID are the client input. The repo resolves them to
	// PlantID, BuID and ProductID inside the locked transaction; callers must not set the IDs.
	PlantUUID            *string
	BuUUID               *string
	ProductUUID          *string
	PlantID              *int
	BuID                 *int
	ProductID            *int
	AffectedQuantity     *string
	SupplierName         *string
	ValidityTill         *time.Time
	AffectedProcess      *string
	RequiredCondition    *string
	ActualDeviation      *string
	ReasonForRequest     *string
	PotentialImpact      *string
	ReferenceComment     *string
	IsRequestApproved    *string
	ApprovalDetails      *string
	IsCapaEffective      *string
	EffectivenessRemarks *string
	// PartNo and SerialNo are submit-time input only: they fill an empty product field when the update
	// submits the request. They are never written as deviation_requests columns.
	PartNo   *string
	SerialNo *string
}

type DeviationRequest struct {
	ID                 int
	UUID               string
	DeviationRequestNo string
	Type               string
	Description        string
	Criticality        string
	Plant              Plant
	BuID               int
	Product            Product
	// PlantUUID, BuUUID, ProductUUID, PartNo and SerialNo carry create input for resolution in the repo.
	PlantUUID            string
	BuUUID               string
	ProductUUID          string
	PartNo               *string
	SerialNo             *string
	AffectedQuantity     string
	SupplierName         *string
	ValidityTill         *time.Time
	AffectedProcess      *string
	RequiredCondition    string
	ActualDeviation      string
	ReasonForRequest     string
	PotentialImpact      string
	ReferenceComment     string
	IsRequestApproved    string
	ApprovalDetails      string
	IsCapaEffective      string
	EffectivenessRemarks string
	Status               string
	CreatedBy            int
	UpdatedBy            int
	CreatedAt            time.Time
	UpdatedAt            time.Time
	DeletedAt            time.Time
	Attachments          []DeviationAttachment
	// BuName is filled by the detail read only.
	BuName string
}

// DeviationWorkflowStepView is one workflow step with its assigned users, for detail responses.
type DeviationWorkflowStepView struct {
	StepName    string
	SequenceNo  int
	Status      string
	StartedAt   *time.Time
	CompletedAt *time.Time
	Users       []DeviationStepUserView
}

// DeviationStepUserView is a step assignee shown by name and status only.
type DeviationStepUserView struct {
	UserUUID string
	Name     string
	Status   string
}

// DeviationCftMemberView is one CFT member with the assessment that member saved.
type DeviationCftMemberView struct {
	UserUUID             string
	Name                 string
	DepartmentUUID       string
	DepartmentName       string
	Status               string
	IsRequestFeasible    string
	FeasibilityRemark    string
	RiskStatus           string
	IsValidationRequired string
	ValidationRemark     string
	Attachments          []DeviationAttachmentView
	Plans                []DeviationActionPlan
}

// DeviationDetail is the read model behind the step-wise detail response.
// It has no numeric IDs, passwords or tokens.
type DeviationDetail struct {
	Request       DeviationRequest
	InitiatorUUID string
	InitiatorName string
	CurrentStep   string
	Steps         []DeviationWorkflowStepView
	CftMembers    []DeviationCftMemberView
	// Action plans of the request, including CAPA implementation plans.
	ActionPlans []DeviationActionPlan
	// Attachments are all active attachments of the request. Members also carry their own.
	Attachments []DeviationAttachmentView
	ApprovedBy  string
	ApprovedAt  *time.Time
	QAManager   string
}

// DeviationListItem is one row of the joined deviation list.
type DeviationListItem struct {
	UUID               string
	DeviationRequestNo string
	Type               string
	Criticality        string
	Status             string
	CurrentStep        string
	PlantUUID          string
	PlantName          string
	BuUUID             string
	BuName             string
	ProductUUID        string
	ProductName        string
	InitiatorUUID      string
	InitiatorName      string
	CreatedAt          time.Time
	UpdatedAt          time.Time
	// ApprovedAt, ApproverUUID and ApproverName come from the completed approval step; empty when not approved.
	ApprovedAt   *time.Time
	ApproverUUID string
	ApproverName string
}

// CftAssessment is one CFT member's assessment. A nil field means "not sent".
type CftAssessment struct {
	IsRequestFeasible    *string
	FeasibilityRemark    *string
	RiskStatus           *string
	IsValidationRequired *string
	ValidationRemark     *string
}

// ApprovalDecision is the PQ Head decision on a request.
type ApprovalDecision struct {
	IsRequestApproved string
	Remark            string
}

// EffectivenessDecision is the QA Manager decision on CAPA effectiveness.
type EffectivenessDecision struct {
	IsCapaEffective string
	Remark          string
}

// CapaImplementation is the QA Manager's CAPA implementation save.
type CapaImplementation struct {
	// PlanUpdates change implementation fields of existing CFT plans.
	PlanUpdates []PlanImplementationUpdate
	// ImplementationPlans are new IMPLEMENT_CAPA_PLAN rows.
	ImplementationPlans []ActionPlanInput
}

// PlanImplementationUpdate updates implementation data of one existing plan. Nil means "not sent".
type PlanImplementationUpdate struct {
	PlanUUID           string
	ImplementationDate *time.Time
	Remark             *string
	Status             *string
}
