package model

import (
	"database/sql"
	"time"
)

type PpapMaster struct {
	ID          int            `db:"id"`
	UUID        sql.NullString `db:"uuid"`
	PpapNumber  string         `db:"ppap_number"`
	PpapPurpose string         `db:"ppap_purpose"`
	Description sql.NullString `db:"description"`
	PpapLevelID string         `db:"ppap_level_id"`
	PpapStatus  string         `db:"ppap_status"`
	Status      string         `db:"status"`
	CreatedBy   int            `db:"created_by"`
	UpdatedBy   sql.NullInt64  `db:"updated_by"`
	CreatedAt   time.Time      `db:"created_at"`
	UpdatedAt   sql.NullTime   `db:"updated_at"`
	DeletedAt   sql.NullTime   `db:"deleted_at"`
}

var PpapMasterModelMap = map[string]FieldStruct{
	"ID":          {MySQLDatatype: "int", FieldName: "id"},
	"UUID":        {MySQLDatatype: "char", FieldName: "uuid"},
	"PpapNumber":  {MySQLDatatype: "varchar", FieldName: "ppap_number"},
	"PpapPurpose": {MySQLDatatype: "varchar", FieldName: "ppap_purpose"},
	"Description": {MySQLDatatype: "text", FieldName: "description"},
	"PpapLevelID": {MySQLDatatype: "enum", FieldName: "ppap_level_id"},
	"PpapStatus":  {MySQLDatatype: "enum", FieldName: "ppap_status"},
	"Status":      {MySQLDatatype: "enum", FieldName: "status"},
	"CreatedBy":   {MySQLDatatype: "int", FieldName: "created_by"},
	"UpdatedBy":   {MySQLDatatype: "int", FieldName: "updated_by"},
	"CreatedAt":   {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":   {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":   {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
