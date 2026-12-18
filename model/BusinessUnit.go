package model

import (
	"database/sql"
	"time"
)

type BusinessUnit struct {
	ID          int64          `db:"id"`
	PlantID     int64          `db:"plant_id"`
	BuCode      string         `db:"bu_code"`
	BuName      string         `db:"bu_name"`
	Description sql.NullString `db:"description"`
	Status      string         `db:"status"`
	CreatedAt   time.Time      `db:"created_at"`
	UpdatedAt   sql.NullTime   `db:"updated_at"`
	DeletedAt   sql.NullTime   `db:"deleted_at"`
}

var BusinessUnitModelMap = map[string]FieldStruct{
	"ID":          {MySQLDatatype: "int", FieldName: "id"},
	"PlantID":     {MySQLDatatype: "int", FieldName: "plant_id"},
	"BuCode":      {MySQLDatatype: "varchar", FieldName: "bu_code"},
	"BuName":      {MySQLDatatype: "varchar", FieldName: "bu_name"},
	"Description": {MySQLDatatype: "text", FieldName: "description"},
	"Status":      {MySQLDatatype: "enum", FieldName: "status"},
	"CreatedAt":   {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":   {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":   {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
