package model

import (
	"database/sql"
	"time"
)

type Department struct {
	ID             int          `db:"id"`
	DepartmentName string       `db:"department_name"`
	Status         string       `db:"status"`
	CreatedAt      time.Time    `db:"created_at"`
	UpdatedAt      sql.NullTime `db:"updated_at"`
	DeletedAt      sql.NullTime `db:"deleted_at"`
}

var DepartmentModelMap = map[string]FieldStruct{
	"ID":             {MySQLDatatype: "int", FieldName: "id"},
	"DepartmentName": {MySQLDatatype: "varchar", FieldName: "department_name"},
	"Status":         {MySQLDatatype: "enum", FieldName: "status"},
	"CreatedAt":      {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":      {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":      {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
