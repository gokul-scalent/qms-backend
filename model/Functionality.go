package model

import (
	"database/sql"
)

type Functionality struct {
	ID                int            `db:"id"`
	UUID              sql.NullString `db:"uuid"`
	FunctionalityName string         `db:"functionality_name"`
	ModuleID          int            `db:"module_id"`
	ApiEndpoint       string         `db:"api_endpoint"`
	ApiMethod         string         `db:"api_method"`
	Status            string         `db:"status"`
	CreatedAt         sql.NullString `db:"created_at"`
	UpdatedAt         sql.NullString `db:"updated_at"`
	CreatedBy         sql.NullInt64  `db:"created_by"`
	UpdatedBy         sql.NullInt64  `db:"updated_by"`
}

var FunctionalityModelMap = map[string]FieldStruct{
	"ID":                {MySQLDatatype: "int", FieldName: "id"},
	"UUID":              {MySQLDatatype: "char", FieldName: "uuid"},
	"FunctionalityName": {MySQLDatatype: "varchar", FieldName: "functionality_name"},
	"ModuleID":          {MySQLDatatype: "int", FieldName: "module_id"},
	"ApiEndpoint":       {MySQLDatatype: "varchar", FieldName: "api_endpoint"},
	"ApiMethod":         {MySQLDatatype: "enum", FieldName: "api_method"},
	"Status":            {MySQLDatatype: "enum", FieldName: "status"},
	"CreatedAt":         {MySQLDatatype: "timestamp", FieldName: "created_at"},
	"UpdatedAt":         {MySQLDatatype: "timestamp", FieldName: "updated_at"},
	"CreatedBy":         {MySQLDatatype: "int", FieldName: "created_by"},
	"UpdatedBy":         {MySQLDatatype: "int", FieldName: "updated_by"},
}
