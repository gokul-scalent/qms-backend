package model

import (
	"database/sql"
	"time"
)

type DeviationRequestsLog struct {
	ID                       int            `db:"id"`
	DeviationRequestID       int            `db:"deviation_request_id"`
	DeviationWorkflowStepsID sql.NullInt64  `db:"deviation_workflow_steps_id"`
	DeviationRequestNo       string         `db:"deviation_request_no"`
	DeviationType            string         `db:"deviation_type"`
	DeviationDescription     string         `db:"deviation_description"`
	Criticality              string         `db:"criticality"`
	PlantID                  int            `db:"plant_id"`
	BuID                     int            `db:"bu_id"`
	ProductID                int            `db:"product_id"`
	ItemCode                 string         `db:"item_code"`
	BatchNo                  string         `db:"batch_no"`
	AffectedQuantity         string         `db:"affected_quantity"`
	SupplierName             sql.NullString `db:"supplier_name"`
	ValIDityTill             sql.NullTime   `db:"validity_till"`
	AffectedProcess          sql.NullString `db:"affected_process"`
	RequiredCondition        sql.NullString `db:"required_condition"`
	ActualDeviation          sql.NullString `db:"actual_deviation"`
	ReasonForRequest         sql.NullString `db:"reason_for_request"`
	PotentialImpact          sql.NullString `db:"potential_impact"`
	ReferenceComment         sql.NullString `db:"reference_comment"`
	IsRequestFeasible        sql.NullString `db:"is_request_feasible"`
	FeasibilityRemark        sql.NullString `db:"feasibility_remark"`
	RiskStatus               sql.NullString `db:"risk_status"`
	InvestigationRemark      sql.NullString `db:"investigation_remark"`
	CapaRemark               sql.NullString `db:"capa_remark"`
	IsRequestApproved        sql.NullString `db:"is_request_approved"`
	ApprovalDetails          sql.NullString `db:"approval_details"`
	IsCapaEffective          sql.NullString `db:"is_capa_effective"`
	EffectivenessRemarks     sql.NullString `db:"effectiveness_remarks"`
	Status                   string         `db:"status"`
	CreatedBy                sql.NullInt64  `db:"created_by"`
	UpdatedBy                sql.NullInt64  `db:"updated_by"`
	CreatedAt                time.Time      `db:"created_at"`
	UpdatedAt                sql.NullTime   `db:"updated_at"`
}

var DeviationRequestsLogModelMap = map[string]FieldStruct{
	"ID":                   {MySQLDatatype: "int", FieldName: "id"},
	"DeviationRequestID":   {MySQLDatatype: "int", FieldName: "deviation_request_id"},
	"DeviationRequestNo":   {MySQLDatatype: "varchar", FieldName: "deviation_request_no"},
	"DeviationType":        {MySQLDatatype: "enum", FieldName: "deviation_type"},
	"DeviationDescription": {MySQLDatatype: "varchar", FieldName: "deviation_description"},
	"Criticality":          {MySQLDatatype: "enum", FieldName: "criticality"},
	"PlantID":              {MySQLDatatype: "int", FieldName: "plant_id"},
	"BuID":                 {MySQLDatatype: "int", FieldName: "bu_id"},
	"ProductID":            {MySQLDatatype: "int", FieldName: "product_id"},
	"ItemCode":             {MySQLDatatype: "varchar", FieldName: "item_code"},
	"BatchNo":              {MySQLDatatype: "varchar", FieldName: "batch_no"},
	"AffectedQuantity":     {MySQLDatatype: "varchar", FieldName: "affected_quantity"},
	"SupplierName":         {MySQLDatatype: "varchar", FieldName: "supplier_name"},
	"ValIDityTill":         {MySQLDatatype: "datetime", FieldName: "validity_till"},
	"AffectedProcess":      {MySQLDatatype: "text", FieldName: "affected_process"},
	"RequiredCondition":    {MySQLDatatype: "text", FieldName: "required_condition"},
	"ActualDeviation":      {MySQLDatatype: "text", FieldName: "actual_deviation"},
	"ReasonForRequest":     {MySQLDatatype: "text", FieldName: "reason_for_request"},
	"PotentialImpact":      {MySQLDatatype: "text", FieldName: "potential_impact"},
	"ReferenceComment":     {MySQLDatatype: "text", FieldName: "reference_comment"},
	"IsRequestFeasible":    {MySQLDatatype: "enum", FieldName: "is_request_feasible"},
	"FeasibilityRemark":    {MySQLDatatype: "text", FieldName: "feasibility_remark"},
	"RiskStatus":           {MySQLDatatype: "enum", FieldName: "risk_status"},
	"InvestigationRemark":  {MySQLDatatype: "text", FieldName: "investigation_remark"},
	"CapaRemark":           {MySQLDatatype: "text", FieldName: "capa_remark"},
	"IsRequestApproved":    {MySQLDatatype: "enum", FieldName: "is_request_approved"},
	"ApprovalDetails":      {MySQLDatatype: "text", FieldName: "approval_details"},
	"IsCapaEffective":      {MySQLDatatype: "enum", FieldName: "is_capa_effective"},
	"EffectivenessRemarks": {MySQLDatatype: "text", FieldName: "effectiveness_remarks"},
	"Status":               {MySQLDatatype: "enum", FieldName: "status"},
	"CreatedBy":            {MySQLDatatype: "int", FieldName: "created_by"},
	"UpdatedBy":            {MySQLDatatype: "int", FieldName: "updated_by"},
	"CreatedAt":            {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":            {MySQLDatatype: "datetime", FieldName: "updated_at"},
}
