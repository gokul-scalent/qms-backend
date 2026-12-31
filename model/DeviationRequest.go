package model

import (
	"database/sql"
	"time"
)

type DeviationRequest struct {
	ID                   int            `db:"id"`
	UUID                 sql.NullString `db:"uuid"`
	DeviationRequestNo   string         `db:"deviation_request_no"`
	Type                 string         `db:"type"`
	Description          string         `db:"description"`
	Criticality          string         `db:"criticality"`
	PlantID              int            `db:"plant_id"`
	BuID                 int            `db:"bu_id"`
	ProductID            int            `db:"product_id"`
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
	CreatedBy            sql.NullInt64  `db:"created_by"`
	UpdatedBy            sql.NullInt64  `db:"updated_by"`
	CreatedAt            time.Time      `db:"created_at"`
	UpdatedAt            time.Time      `db:"updated_at"`
	DeletedAt            sql.NullTime   `db:"deleted_at"`
}

// DeviationListRow is one row of the joined deviation list query. Column
// aliases in the query must match the db tags. Numeric IDs are never selected
// into this struct.
type DeviationListRow struct {
	UUID               string         `db:"uuid"`
	DeviationRequestNo string         `db:"deviation_request_no"`
	Type               string         `db:"type"`
	Criticality        string         `db:"criticality"`
	Status             string         `db:"status"`
	CreatedAt          time.Time      `db:"created_at"`
	PlantUUID          string         `db:"plant_uuid"`
	PlantName          string         `db:"plant_name"`
	BuUUID             string         `db:"bu_uuid"`
	BuName             string         `db:"bu_name"`
	ProductUUID        string         `db:"product_uuid"`
	ProductName        string         `db:"product_name"`
	CreatorUUID        sql.NullString `db:"creator_uuid"`
	CreatorFirstName   sql.NullString `db:"creator_first_name"`
	CreatorLastName    sql.NullString `db:"creator_last_name"`
	CurrentStepName    sql.NullString `db:"current_step_name"`
	ApprovedAt         sql.NullTime   `db:"approved_at"`
	ApproverUUID       sql.NullString `db:"approver_uuid"`
	ApproverFirstName  sql.NullString `db:"approver_first_name"`
	ApproverLastName   sql.NullString `db:"approver_last_name"`
}

var DeviationRequestModelMap = map[string]FieldStruct{
	"ID":                   {MySQLDatatype: "int", FieldName: "dr.id"},
	"UUID":                 {MySQLDatatype: "char", FieldName: "dr.uuid"},
	"DeviationRequestNo":   {MySQLDatatype: "varchar", FieldName: "dr.deviation_request_no"},
	"Type":                 {MySQLDatatype: "enum", FieldName: "dr.type"},
	"Description":          {MySQLDatatype: "varchar", FieldName: "dr.description"},
	"Criticality":          {MySQLDatatype: "enum", FieldName: "dr.criticality"},
	"PlantID":              {MySQLDatatype: "int", FieldName: "dr.plant_id"},
	"BuID":                 {MySQLDatatype: "int", FieldName: "dr.bu_id"},
	"ProductID":            {MySQLDatatype: "int", FieldName: "dr.product_id"},
	"AffectedQuantity":     {MySQLDatatype: "varchar", FieldName: "dr.affected_quantity"},
	"SupplierName":         {MySQLDatatype: "varchar", FieldName: "dr.supplier_name"},
	"ValIDityTill":         {MySQLDatatype: "datetime", FieldName: "dr.validity_till"},
	"AffectedProcess":      {MySQLDatatype: "text", FieldName: "dr.affected_process"},
	"RequiredCondition":    {MySQLDatatype: "text", FieldName: "dr.required_condition"},
	"ActualDeviation":      {MySQLDatatype: "text", FieldName: "dr.actual_deviation"},
	"ReasonForRequest":     {MySQLDatatype: "text", FieldName: "dr.reason_for_request"},
	"PotentialImpact":      {MySQLDatatype: "text", FieldName: "dr.potential_impact"},
	"ReferenceComment":     {MySQLDatatype: "text", FieldName: "dr.reference_comment"},
	"IsRequestApproved":    {MySQLDatatype: "enum", FieldName: "dr.is_request_approved"},
	"ApprovalDetails":      {MySQLDatatype: "text", FieldName: "dr.approval_details"},
	"IsCapaEffective":      {MySQLDatatype: "enum", FieldName: "dr.is_capa_effective"},
	"EffectivenessRemarks": {MySQLDatatype: "text", FieldName: "dr.effectiveness_remarks"},
	"Status":               {MySQLDatatype: "enum", FieldName: "dr.status"},
	"CreatedBy":            {MySQLDatatype: "int", FieldName: "dr.created_by"},
	"UpdatedBy":            {MySQLDatatype: "int", FieldName: "dr.updated_by"},
	"CreatedAt":            {MySQLDatatype: "datetime", FieldName: "dr.created_at"},
	"UpdatedAt":            {MySQLDatatype: "datetime", FieldName: "dr.updated_at"},
	"DeletedAt":            {MySQLDatatype: "datetime", FieldName: "dr.deleted_at"},
	"PlantUUID":            {MySQLDatatype: "char", FieldName: "p.uuid"},
	"PlantName":            {MySQLDatatype: "varchar", FieldName: "p.plant_name"},
	"BuUUID":               {MySQLDatatype: "char", FieldName: "bu.uuid"},
	"BuName":               {MySQLDatatype: "varchar", FieldName: "bu.name"},
	"ProductUUID":          {MySQLDatatype: "char", FieldName: "pr.uuid"},
	"ProductName":          {MySQLDatatype: "varchar", FieldName: "pr.product_name"},
	"CreatorUUID":          {MySQLDatatype: "char", FieldName: "cu.uuid"},
	"CurrentStepName":      {MySQLDatatype: "varchar", FieldName: "cs.step_name"},
}
