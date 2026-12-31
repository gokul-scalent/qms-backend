package model

import (
	"database/sql"
)

type Module struct {
	ID         int            `db:"id"`
	UUID       sql.NullString `db:"uuid"`
	ModuleName string         `db:"module_name"`
	Status     string         `db:"status"`
	CreatedAt  sql.NullString `db:"created_at"`
	UpdatedAt  sql.NullString `db:"updated_at"`
	CreatedBy  sql.NullInt64  `db:"created_by"`
	UpdatedBy  sql.NullInt64  `db:"updated_by"`
}

var ModuleModelMap = map[string]FieldStruct{
	"ID":         {MySQLDatatype: "int", FieldName: "id"},
	"UUID":       {MySQLDatatype: "char", FieldName: "uuid"},
	"ModuleName": {MySQLDatatype: "varchar", FieldName: "module_name"},
	"Status":     {MySQLDatatype: "enum", FieldName: "status"},
	"CreatedAt":  {MySQLDatatype: "timestamp", FieldName: "created_at"},
	"UpdatedAt":  {MySQLDatatype: "timestamp", FieldName: "updated_at"},
	"CreatedBy":  {MySQLDatatype: "int", FieldName: "created_by"},
	"UpdatedBy":  {MySQLDatatype: "int", FieldName: "updated_by"},
}
