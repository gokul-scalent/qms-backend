package model

import (
	"database/sql"
	"time"
)

type DeviationActionPlan struct {
	ID                 int            `db:"id"`
	UUID               sql.NullString `db:"uuid"`
	DeviationRequestID int            `db:"deviation_request_id"`
	PlanType           string         `db:"plan_type"`
	RootCause          sql.NullString `db:"root_cause"`
	ActionPlan         sql.NullString `db:"action_plan"`
	TargetDate         sql.NullTime   `db:"target_date"`
	ImplementationDate sql.NullTime   `db:"implementation_date"`
	Remark             sql.NullString `db:"remark"`
	Status             string         `db:"status"`
	ResponsibleUser    int            `db:"responsible_user"`
	CreatedBy          int            `db:"created_by"`
	CreatedAt          time.Time      `db:"created_at"`
	UpdatedAt          sql.NullTime   `db:"updated_at"`
	DeletedAt          sql.NullString `db:"deleted_at"`
}

var DeviationActionPlanModelMap = map[string]FieldStruct{
	"ID":                 {MySQLDatatype: "int", FieldName: "id"},
	"UUID":               {MySQLDatatype: "char", FieldName: "uuid"},
	"DeviationRequestID": {MySQLDatatype: "int", FieldName: "deviation_request_id"},
	"PlanType":           {MySQLDatatype: "enum", FieldName: "plan_type"},
	"RootCause":          {MySQLDatatype: "varchar", FieldName: "root_cause"},
	"ActionPlan":         {MySQLDatatype: "varchar", FieldName: "action_plan"},
	"TargetDate":         {MySQLDatatype: "datetime", FieldName: "target_date"},
	"ImplementationDate": {MySQLDatatype: "datetime", FieldName: "implementation_date"},
	"Remark":             {MySQLDatatype: "varchar", FieldName: "remark"},
	"Status":             {MySQLDatatype: "enum", FieldName: "status"},
	"ResponsibleUser":    {MySQLDatatype: "int", FieldName: "responsible_user"},
	"CreatedBy":          {MySQLDatatype: "int", FieldName: "created_by"},
	"CreatedAt":          {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":          {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":          {MySQLDatatype: "char", FieldName: "deleted_at"},
}
