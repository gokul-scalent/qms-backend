package model

import (
	"database/sql"
	"time"
)

type DeviationAttachment struct {
	ID                    int            `db:"id"`
	UUID                  sql.NullString `db:"uuid"`
	DeviationRequestID    int            `db:"deviation_request_id"`
	DeviationActionPlanID sql.NullInt64  `db:"deviation_action_plan_id"`
	AttachmentType        string         `db:"attachment_type"`
	FilePath              sql.NullString `db:"file_path"`
	CreatedBy             sql.NullInt64  `db:"created_by"`
	UpdatedBy             sql.NullInt64  `db:"updated_by"`
	CreatedAt             time.Time      `db:"created_at"`
	UpdatedAt             sql.NullTime   `db:"updated_at"`
	DeletedAt             sql.NullTime   `db:"deleted_at"`
}

// DeviationAttachmentDetailRow is one attachment row of the deviation detail read, joined with
// the uploader name and the linked action plan UUID. It holds no file content.
type DeviationAttachmentDetailRow struct {
	UUID           string         `db:"uuid"`
	AttachmentType string         `db:"attachment_type"`
	FilePath       sql.NullString `db:"file_path"`
	CreatedAt      time.Time      `db:"created_at"`
	CreatedBy      sql.NullInt64  `db:"created_by"`
	UploaderName   string         `db:"uploader_name"`
	ActionPlanUUID sql.NullString `db:"action_plan_uuid"`
}

var DeviationAttachmentModelMap = map[string]FieldStruct{
	"ID":                 {MySQLDatatype: "int", FieldName: "id"},
	"UUID":               {MySQLDatatype: "char", FieldName: "uuid"},
	"DeviationRequestID": {MySQLDatatype: "int", FieldName: "deviation_request_id"},
	"AttachmentType":     {MySQLDatatype: "enum", FieldName: "attachment_type"},
	"FilePath":           {MySQLDatatype: "text", FieldName: "file_path"},
	"CreatedBy":          {MySQLDatatype: "int", FieldName: "created_by"},
	"UpdatedBy":          {MySQLDatatype: "int", FieldName: "updated_by"},
	"CreatedAt":          {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":          {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":          {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
