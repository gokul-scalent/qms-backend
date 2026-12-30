package model

import (
	"database/sql"
	"time"
)

type DeviationWorkflowStep struct {
	ID                 int          `db:"id"`
	DeviationRequestID int          `db:"deviation_request_id"`
	StepName           string       `db:"step_name"`
	SequenceNo         int          `db:"sequence_no"`
	Status             string       `db:"status"`
	StartedAt          sql.NullTime `db:"started_at"`
	CompletedAt        sql.NullTime `db:"completed_at"`
	CreatedAt          time.Time    `db:"created_at"`
	UpdatedAt          time.Time    `db:"updated_at"`
}

var DeviationWorkflowStepModelMap = map[string]FieldStruct{
	"ID":                 {MySQLDatatype: "int", FieldName: "id"},
	"DeviationRequestID": {MySQLDatatype: "int", FieldName: "deviation_request_id"},
	"StepName":           {MySQLDatatype: "enum", FieldName: "step_name"},
	"SequenceNo":         {MySQLDatatype: "int", FieldName: "sequence_no"},
	"Status":             {MySQLDatatype: "enum", FieldName: "status"},
	"StartedAt":          {MySQLDatatype: "datetime", FieldName: "started_at"},
	"CompletedAt":        {MySQLDatatype: "datetime", FieldName: "completed_at"},
	"CreatedAt":          {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":          {MySQLDatatype: "datetime", FieldName: "updated_at"},
}
