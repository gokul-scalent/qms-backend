package model

import (
	"database/sql"
	"time"
)

type DocumentCategoryMaster struct {
	ID           int            `db:"id"`
	UUID         sql.NullString `db:"uuid"`
	Level        string         `db:"level"`
	CategoryName string         `db:"category_name"`
	Status       string         `db:"status"`
	CreatedAt    time.Time      `db:"created_at"`
	UpdatedAt    sql.NullTime   `db:"updated_at"`
	DeletedAt    sql.NullTime   `db:"deleted_at"`
}

var DocumentCategoryMasterModelMap = map[string]FieldStruct{
	"ID":           {MySQLDatatype: "int", FieldName: "id"},
	"UUID":         {MySQLDatatype: "char", FieldName: "uuid"},
	"Level":        {MySQLDatatype: "enum", FieldName: "level"},
	"CategoryName": {MySQLDatatype: "varchar", FieldName: "category_name"},
	"Status":       {MySQLDatatype: "enum", FieldName: "status"},
	"CreatedAt":    {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":    {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":    {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
