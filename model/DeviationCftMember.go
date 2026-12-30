package model

import (
	"database/sql"
	"time"
)

type DeviationCftMember struct {
	ID                   int            `db:"id"`
	DeviationRequestID   int            `db:"deviation_request_id"`
	DepartmentID         int            `db:"department_id"`
	UserID               int            `db:"user_id"`
	IsRequestFeasible    sql.NullString `db:"is_request_feasible"`
	FeasibilityRemark    sql.NullString `db:"feasibility_remark"`
	RiskStatus           sql.NullString `db:"risk_status"`
	IsValIDationRequired sql.NullString `db:"is_validation_required"`
	ValIDationRemark     sql.NullString `db:"validation_remark"`
	CreatedAt            time.Time      `db:"created_at"`
	UpdatedAt            sql.NullTime   `db:"updated_at"`
	DeletedAt            sql.NullTime   `db:"deleted_at"`
}

var DeviationCftMemberModelMap = map[string]FieldStruct{
	"ID":                   {MySQLDatatype: "int", FieldName: "id"},
	"DeviationRequestID":   {MySQLDatatype: "int", FieldName: "deviation_request_id"},
	"DepartmentID":         {MySQLDatatype: "int", FieldName: "department_id"},
	"UserID":               {MySQLDatatype: "int", FieldName: "user_id"},
	"IsRequestFeasible":    {MySQLDatatype: "enum", FieldName: "is_request_feasible"},
	"FeasibilityRemark":    {MySQLDatatype: "text", FieldName: "feasibility_remark"},
	"RiskStatus":           {MySQLDatatype: "enum", FieldName: "risk_status"},
	"IsValIDationRequired": {MySQLDatatype: "enum", FieldName: "is_validation_required"},
	"ValIDationRemark":     {MySQLDatatype: "varchar", FieldName: "validation_remark"},
	"CreatedAt":            {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":            {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":            {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
