package model

import (
	"database/sql"
	"time"
)

type ManufacturingLine struct {
	ID        int            `db:"id"`
	UUID      sql.NullString `db:"uuid"`
	Name      string         `db:"name"`
	Status    string         `db:"status"`
	CreatedAt time.Time      `db:"created_at"`
	UpdatedAt sql.NullTime   `db:"updated_at"`
	DeletedAt sql.NullTime   `db:"deleted_at"`
}

var ManufacturingLineModelMap = map[string]FieldStruct{
	"ID":        {MySQLDatatype: "int", FieldName: "id"},
	"UUID":      {MySQLDatatype: "char", FieldName: "uuid"},
	"Name":      {MySQLDatatype: "varchar", FieldName: "name"},
	"Status":    {MySQLDatatype: "enum", FieldName: "status"},
	"CreatedAt": {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt": {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt": {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
