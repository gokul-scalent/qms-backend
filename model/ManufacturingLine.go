package model

import (
	"database/sql"
	"time"
)

type ManufacturingLine struct {
	ID        int            `db:"id"`
	UUID      sql.NullString `db:"uuid"`
	PlantID   int            `db:"plant_id"`
	BuID      int            `db:"business_unit_id"`
	Name      string         `db:"name"`
	Status    string         `db:"status"`
	CreatedAt time.Time      `db:"created_at"`
	UpdatedAt sql.NullTime   `db:"updated_at"`
	DeletedAt sql.NullTime   `db:"deleted_at"`
	PlantName string         `db:"plant_name"`
	BuName    string         `db:"bu_name"`
	PlantUUID string         `db:"plant_uuid"`
	BuUUID    string         `db:"bu_uuid"`
}

var ManufacturingLineModelMap = map[string]FieldStruct{
	"ID":        {MySQLDatatype: "int", FieldName: "id"},
	"UUID":      {MySQLDatatype: "char", FieldName: "uuid"},
	"PlantID":   {MySQLDatatype: "int", FieldName: "plant_id"},
	"BuID":      {MySQLDatatype: "int", FieldName: "business_unit_id"},
	"Name":      {MySQLDatatype: "varchar", FieldName: "name"},
	"Status":    {MySQLDatatype: "enum", FieldName: "status"},
	"CreatedAt": {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt": {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt": {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
