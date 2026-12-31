package model

import (
	"database/sql"
	"time"
)

// The rows below are read by the deviation detail queries. Column aliases in the queries must
// match the db tags. IDs marked "internal" are used by the repo and converter to chain queries and
// to group rows; they are never copied into a response.

// DeviationDetailRequestRow is the request row joined with plant, business unit, product and creator.
type DeviationDetailRequestRow struct {
	ID                   int            `db:"id"` // internal
	UUID                 string         `db:"uuid"`
	DeviationRequestNo   string         `db:"deviation_request_no"`
	Type                 string         `db:"type"`
	Description          string         `db:"description"`
	Criticality          string         `db:"criticality"`
	AffectedQuantity     string         `db:"affected_quantity"`
	SupplierName         sql.NullString `db:"supplier_name"`
	ValidityTill         sql.NullTime   `db:"validity_till"`
	AffectedProcess      sql.NullString `db:"affected_process"`
	RequiredCondition    sql.NullString `db:"required_condition"`
	ActualDeviation      sql.NullString `db:"actual_deviation"`
	ReasonForRequest     sql.NullString `db:"reason_for_request"`
	PotentialImpact      sql.NullString `db:"potential_impact"`
	ReferenceComment     sql.NullString `db:"reference_comment"`
	IsRequestApproved    sql.NullString `db:"is_request_approved"`
	ApprovalDetails      sql.NullString `db:"approval_details"`
	IsCapaEffective      sql.NullString `db:"is_capa_effective"`
	EffectivenessRemarks sql.NullString `db:"effectiveness_remarks"`
	Status               string         `db:"status"`
	CreatedAt            time.Time      `db:"created_at"`
	UpdatedAt            time.Time      `db:"updated_at"`
	PlantUUID            string         `db:"plant_uuid"`
	PlantName            string         `db:"plant_name"`
	BuUUID               string         `db:"bu_uuid"`
	BuName               string         `db:"bu_name"`
	ProductUUID          string         `db:"product_uuid"`
	ProductName          string         `db:"product_name"`
	PartNo               sql.NullString `db:"part_no"`
	SerialNo             sql.NullString `db:"product_serial_no"`
	CreatorUUID          sql.NullString `db:"creator_uuid"`
	CreatorFirstName     sql.NullString `db:"creator_first_name"`
	CreatorLastName      sql.NullString `db:"creator_last_name"`
}

// DeviationDetailStepRow is one workflow step joined with one of its step-users. A step without
// users appears once with null user columns.
type DeviationDetailStepRow struct {
	StepID      int            `db:"step_id"` // internal
	StepName    string         `db:"step_name"`
	SequenceNo  int            `db:"sequence_no"`
	Status      string         `db:"status"`
	StartedAt   sql.NullTime   `db:"started_at"`
	CompletedAt sql.NullTime   `db:"completed_at"`
	UserStatus  sql.NullString `db:"user_status"`
	UserUUID    sql.NullString `db:"user_uuid"`
	FirstName   sql.NullString `db:"user_first_name"`
	LastName    sql.NullString `db:"user_last_name"`
}

// DeviationDetailCftRow is one CFT member joined with the department and the user.
type DeviationDetailCftRow struct {
	UserID               int            `db:"user_id"` // internal, matches created_by of plans and attachments
	UserUUID             sql.NullString `db:"user_uuid"`
	FirstName            sql.NullString `db:"user_first_name"`
	LastName             sql.NullString `db:"user_last_name"`
	DepartmentUUID       sql.NullString `db:"department_uuid"`
	DepartmentName       sql.NullString `db:"department_name"`
	IsRequestFeasible    sql.NullString `db:"is_request_feasible"`
	FeasibilityRemark    sql.NullString `db:"feasibility_remark"`
	RiskStatus           sql.NullString `db:"risk_status"`
	IsValidationRequired sql.NullString `db:"is_validation_required"`
	ValidationRemark     sql.NullString `db:"validation_remark"`
}

// DeviationDetailPlanRow is one action plan (any type) joined with the responsible user.
type DeviationDetailPlanRow struct {
	UUID               sql.NullString `db:"uuid"`
	PlanType           string         `db:"plan_type"`
	RootCause          sql.NullString `db:"root_cause"`
	ActionPlan         sql.NullString `db:"action_plan"`
	TargetDate         sql.NullTime   `db:"target_date"`
	ImplementationDate sql.NullTime   `db:"implementation_date"`
	Remark             sql.NullString `db:"remark"`
	Status             string         `db:"status"`
	CreatedBy          sql.NullInt64  `db:"created_by"` // internal, groups plans by CFT member
	CreatedAt          time.Time      `db:"created_at"`
	ResponsibleUUID    sql.NullString `db:"responsible_uuid"`
	ResponsibleFirst   sql.NullString `db:"responsible_first_name"`
	ResponsibleLast    sql.NullString `db:"responsible_last_name"`
}
