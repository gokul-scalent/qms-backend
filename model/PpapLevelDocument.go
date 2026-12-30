package model

import (
	"database/sql"
	"time"
)

type PpapLevelDocument struct {
	ID           int            `db:"id"`
	UUID         sql.NullString `db:"uuid"`
	DocumentName string         `db:"document_name"`
	Level        string         `db:"level"`
	IsMandatory  bool           `db:"is_mandatory"`
	Status       string         `db:"status"`
	CreatedAt    time.Time      `db:"created_at"`
	UpdatedAt    sql.NullTime   `db:"updated_at"`
	DeletedAt    sql.NullTime   `db:"deleted_at"`
}

var PpapLevelDocumentModelMap = map[string]FieldStruct{
	"ID":           {MySQLDatatype: "int", FieldName: "id"},
	"UUID":         {MySQLDatatype: "char", FieldName: "uuid"},
	"DocumentName": {MySQLDatatype: "varchar", FieldName: "document_name"},
	"Level":        {MySQLDatatype: "enum", FieldName: "level"},
	"IsMandatory":  {MySQLDatatype: "tinyint", FieldName: "is_mandatory"},
	"Status":       {MySQLDatatype: "enum", FieldName: "status"},
	"CreatedAt":    {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":    {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":    {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
