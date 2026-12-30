package model

import (
	"database/sql"
	"time"
)

type DeviationWorkflowStepsUser struct {
	ID                       int          `db:"id"`
	DeviationWorkflowStepsID int          `db:"deviation_workflow_steps_id"`
	AssignedUserID           int          `db:"assigned_user_id"`
	Status                   string       `db:"status"`
	AssignedAt               time.Time    `db:"assigned_at"`
	CompletedAt              sql.NullTime `db:"completed_at"`
	CreatedAt                time.Time    `db:"created_at"`
	UpdatedAt                time.Time    `db:"updated_at"`
}

var DeviationWorkflowStepsUserModelMap = map[string]FieldStruct{
	"ID":                       {MySQLDatatype: "int", FieldName: "id"},
	"DeviationWorkflowStepsID": {MySQLDatatype: "int", FieldName: "deviation_workflow_steps_id"},
	"AssignedUserID":           {MySQLDatatype: "int", FieldName: "assigned_user_id"},
	"Status":                   {MySQLDatatype: "enum", FieldName: "status"},
	"AssignedAt":               {MySQLDatatype: "datetime", FieldName: "assigned_at"},
	"CompletedAt":              {MySQLDatatype: "datetime", FieldName: "completed_at"},
	"CreatedAt":                {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":                {MySQLDatatype: "datetime", FieldName: "updated_at"},
}
